package jobs

import (
	"fmt"
	service "j-ticketing/internal/core/services"
	"j-ticketing/internal/db/repositories"
	"log"
)

type InitiateOrderService struct {
	orderTicketGroupRepo *repositories.OrderTicketGroupRepository
	customerService      service.CustomerService
}

// NewInitiateOrderService creates a new InitiateOrderService
func NewInitiateOrderService(
	orderTicketGroupRepo *repositories.OrderTicketGroupRepository,
	customerService service.CustomerService,
) *InitiateOrderService {
	return &InitiateOrderService{
		orderTicketGroupRepo: orderTicketGroupRepo,
		customerService:      customerService,
	}
}

func (s *InitiateOrderService) ProcessInitiateOrders() (int, error) {
	orders, err := s.orderTicketGroupRepo.FindAllInitiateOrders()
	if err != nil {
		return 0, fmt.Errorf("error finding initiate orders to process: %w", err)
	}

	log.Printf("Found %d initiate orders to process", len(orders))

	processedCount := 0

	// Process each order
	for _, order := range orders {
		order.TransactionStatus = "failed"
		err := s.orderTicketGroupRepo.Update(&order)
		if err != nil {
			log.Printf("Error processing initiate order %s: %v", order.OrderTicketGroupId, err)
		} else {
			processedCount++

			err = s.customerService.CreateCustomerLog("purchase", "Purchase Failed", "Ticket package is automatically updated from 'initiate' status to 'failed' for order no: "+order.OrderNo, order.Customer)
		}
	}

	return processedCount, nil
}
