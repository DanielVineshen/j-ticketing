package jobs

import (
	"fmt"
	"j-ticketing/internal/db/repositories"
	"log"
)

type InitiateOrderService struct {
	orderTicketGroupRepo *repositories.OrderTicketGroupRepository
}

// NewInitiateOrderService creates a new InitiateOrderService
func NewInitiateOrderService(
	orderTicketGroupRepo *repositories.OrderTicketGroupRepository,
) *InitiateOrderService {
	return &InitiateOrderService{
		orderTicketGroupRepo: orderTicketGroupRepo,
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
		}
	}

	return processedCount, nil
}
