package jobs

import (
	"fmt"
	"j-ticketing/internal/db/repositories"
	"log"
)

type PendingOrderService struct {
	orderTicketGroupRepo *repositories.OrderTicketGroupRepository
}

// NewPendingOrderService creates a new PendingOrderService
func NewPendingOrderService(
	orderTicketGroupRepo *repositories.OrderTicketGroupRepository,
) *PendingOrderService {
	return &PendingOrderService{
		orderTicketGroupRepo: orderTicketGroupRepo,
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
		}
	}

	return processedCount, nil
}
