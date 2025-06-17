// File: j-ticketing/internal/scheduler/jobs/email_processing_service.go
package jobs

import (
	"fmt"
	"j-ticketing/internal/core/dto/payment"
	services "j-ticketing/internal/core/services"
	"j-ticketing/internal/db/models"
	"j-ticketing/internal/db/repositories"
	"j-ticketing/pkg/email"
	"j-ticketing/pkg/utils"
	"log"
	"strings"
)

// EmailProcessingService handles processing of ticket orders
type EmailProcessingService struct {
	paymentService       *services.PaymentService
	orderTicketGroupRepo *repositories.OrderTicketGroupRepository
	orderTicketInfoRepo  *repositories.OrderTicketInfoRepository
	emailService         email.EmailService
	ticketGroupService   *services.TicketGroupService
	pdfService           *services.PDFService
	orderService         *services.OrderService
}

// NewEmailProcessingService creates a new EmailProcessingService
func NewEmailProcessingService(
	paymentService *services.PaymentService,
	orderTicketGroupRepo *repositories.OrderTicketGroupRepository,
	orderTicketInfoRepo *repositories.OrderTicketInfoRepository,
	emailService email.EmailService,
	ticketGroupService *services.TicketGroupService,
	pdfService *services.PDFService,
	orderService *services.OrderService,
) *EmailProcessingService {
	return &EmailProcessingService{
		paymentService:       paymentService,
		orderTicketGroupRepo: orderTicketGroupRepo,
		orderTicketInfoRepo:  orderTicketInfoRepo,
		emailService:         emailService,
		ticketGroupService:   ticketGroupService,
		pdfService:           pdfService,
		orderService:         orderService,
	}
}

func (s *EmailProcessingService) ProcessPendingOrders() (int, error) {
	// Retrieve orders that need processing, limit to 50 at a time to avoid overload
	orders, err := s.orderTicketGroupRepo.FindEmailPendingOrderTicketGroups()
	if err != nil {
		return 0, fmt.Errorf("error finding orders to process: %w", err)
	}

	log.Printf("Found %d orders to process", len(orders))

	processedCount := 0

	// Process each order
	for _, order := range orders {
		if err := s.processOrder(&order); err != nil {
			log.Printf("Error processing order %s: %v", order.OrderTicketGroupId, err)
		} else {
			processedCount++
		}
	}

	return processedCount, nil
}

// processOrder processes a single order
func (s *EmailProcessingService) processOrder(order *models.OrderTicketGroup) error {
	log.Printf("Processing ticket group order ID: %v", order.TicketGroupId)

	orderTicketInfos, err := s.orderTicketInfoRepo.FindByOrderTicketGroupID(order.OrderTicketGroupId)
	if err != nil {
		return fmt.Errorf("error finding order ticker infos to process: %w", err)
	}

	ticketGroup, err := s.ticketGroupService.GetTicketGroup(order.TicketGroupId)
	if err != nil {
		log.Printf("Error finding ticket group %s: %v", order.TicketGroupId, err)
	}

	var orderItems []email.OrderInfo
	var ticketInfos []email.TicketInfo
	if orderTicketInfos[0].EncryptedId == "" {
		if ticketGroup.IsTicketInternal {
			_, orderItems, ticketInfos, err = s.paymentService.GenerateInternalQRCodes(order.OrderNo)
		} else {
			// Only call the Zoo API if payment was successful
			order, orderItems, ticketInfos, err = s.paymentService.PostToZooAPI(order.OrderNo)
			if err != nil {
				// Check if the error message contains "Expired transaction date."
				if strings.Contains(err.Error(), "Expired transaction date.") && order != nil {
					log.Printf("Order %s has expired transaction date, handling expired transaction logic", order.OrderNo)

					//err = s.orderService.CreateOrderTicketLog("order", "Transaction Expired", "Order transaction date has expired", "QR Service", order)
					//if err != nil {
					//	log.Printf("Failed to create order ticket log for expired transaction: %v", err)
					//}

					// Sent as email true as there is no point in trying to get expired qr codes
					order.IsEmailSent = true
					err := s.orderTicketGroupRepo.Update(order)
					if err != nil {
						return err
					}

					// Skip further processing for this order
					return fmt.Errorf("transaction date expired for order %s", order.OrderNo)
				}

				log.Printf("Error posting to Johor Zoo API: %v", err)
				return err
			} else {
				err = s.orderService.CreateOrderTicketLog("order", "QR Code Assigned", "Order was assigned with qr codes for each ticket", "QR Service", order)
				if err != nil {
					return err
				}
			}
		}
	} else {
		log.Printf("Ticket group qr codes has already been processed and will be skipped")
		var zooTicketInfos []payment.ZooTicketInfo
		for _, ticket := range orderTicketInfos {
			zooTicketInfos = append(zooTicketInfos, payment.ZooTicketInfo{
				TWBID:       ticket.Twbid.String,
				ItemId:      ticket.ItemId,
				EncryptedID: ticket.EncryptedId,
				AdmitDate:   ticket.AdmitDate,
				UnitPrice:   fmt.Sprintf("%.2f", ticket.UnitPrice),
				ItemDesc:    ticket.ItemDesc1,
				ItemDesc2:   ticket.ItemDesc2,
				ItemDesc3:   ticket.ItemDesc3,
			})
		}

		ticketInfos = s.paymentService.ConvertZooTicketsToTicketInfo(zooTicketInfos, order.LangChosen)

		orderItems = s.paymentService.ConvertZooTicketsToOrderItems(zooTicketInfos, order.LangChosen)
	}

	total := utils.CalculateOrderTotal(orderItems)

	var ticketGroupName string
	if order.LangChosen == "bm" {
		ticketGroupName = ticketGroup.GroupNameBm
	} else if order.LangChosen == "en" {
		ticketGroupName = ticketGroup.GroupNameEn
	} else if order.LangChosen == "cn" {
		ticketGroupName = ticketGroup.GroupNameCn
	} else {
		ticketGroupName = ""
	}
	orderOverview := email.OrderOverview{
		TicketGroup:  ticketGroupName,
		FullName:     order.BuyerName,
		PurchaseDate: order.TransactionDate,
		EntryDate:    orderItems[0].EntryDate,
		Quantity:     len(orderItems),
		OrderNumber:  order.OrderNo,
		Total:        total,
	}

	pdfBytes, pdfFilename, err := s.pdfService.GenerateTicketPDF(orderOverview, orderItems, ticketInfos, order.LangChosen)
	if err != nil {
		log.Printf("Error generating PDF: %v", err)
	}

	// Create attachment if PDF was successfully generated
	var pdfAttachment email.Attachment
	if err == nil && pdfBytes != nil {
		pdfAttachment = email.Attachment{
			Name:    pdfFilename,
			Content: pdfBytes,
			Type:    "application/pdf",
		}
	}

	err = s.emailService.SendTicketsEmail(order.BuyerEmail, orderOverview, orderItems, ticketInfos, []email.Attachment{pdfAttachment}, order.LangChosen)
	if err != nil {
		log.Printf("Failed to send tickets email to %s: %v", order.BuyerEmail, err)
		// Continue anyway since the password has been reset
	} else {
		err = s.orderService.CreateOrderTicketLog("order", "Email Sent", "Email for the order was successfully sent out with its receipt", "Email Service", order)
		if err != nil {
			return err
		}

		order.IsEmailSent = true
		// Save the updated order
		err = s.paymentService.UpdateOrderTicketGroup(order)
		if err != nil {
			log.Printf("Failed to update order ticket group: %v", err)
		}
	}

	log.Printf("Successfully processed order")
	return nil
}
