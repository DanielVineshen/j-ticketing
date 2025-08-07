package jobs

import (
	"fmt"
	service "j-ticketing/internal/core/services"
	"j-ticketing/internal/db/repositories"
	"log"
)

type PendingOrderService struct {
	orderTicketGroupRepo *repositories.OrderTicketGroupRepository
	customerService      service.CustomerService
}

// NewPendingOrderService creates a new PendingOrderService
func NewPendingOrderService(
	orderTicketGroupRepo *repositories.OrderTicketGroupRepository,
	customerService service.CustomerService,
) *PendingOrderService {
	return &PendingOrderService{
		orderTicketGroupRepo: orderTicketGroupRepo,
		customerService:      customerService,
	}
}

func (s *PendingOrderService) ProcessPendingOrders() (int, error) {
	orders, err := s.orderTicketGroupRepo.FindAllPendingOrders()
	if err != nil {
		return 0, fmt.Errorf("error finding pending orders to process: %w", err)
	}

	log.Printf("Found %d pending orders to process", len(orders))

	processedCount := 0

	// Process each order
	for _, order := range orders {
		order.TransactionStatus = "failed"
		err := s.orderTicketGroupRepo.Update(&order)
		if err != nil {
			log.Printf("Error processing pending order %s: %v", order.OrderTicketGroupId, err)
		} else {
			processedCount++

			err = s.customerService.CreateCustomerLog("purchase", "Purchase Failed", "Ticket package is automatically updated from 'pending' status to 'failed' for order no: "+order.OrderNo, order.Customer)
		}
	}

	return processedCount, nil
}
