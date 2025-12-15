package mocks

import (
	"time"

	"github.com/j-1in/foodiary/internal/models"
)

var mockRestaurant = models.Restaurant{
	ID:       1,
	UserID:   1,
	Name:     "An old silent pond",
	Location: "Kyoto",
	Notes:    "Serene atmosphere",
	Rating:   5,
	Created:  time.Now(),
}

type RestaurantModel struct{}

// Mock Insert adds a restaurant for a user and returns a fake ID.
func (m *RestaurantModel) Insert(userID int, name, location, notes string, rating int) (int, error) {
	return 2, nil
}

func (m *RestaurantModel) Get(id int) (models.Restaurant, error) {
	switch id {
	case 1:
		return mockRestaurant, nil
	default:
		return models.Restaurant{}, models.ErrNoRecord
	}
}

func (m *RestaurantModel) LatestByUser(userID int, sort string, dir string) ([]models.Restaurant, error) {
	// Return the mock restaurant only if userID matches
	if userID == mockRestaurant.UserID {
		return []models.Restaurant{mockRestaurant}, nil
	}
	return []models.Restaurant{}, nil
}
