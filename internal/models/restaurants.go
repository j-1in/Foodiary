package models

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Restaurant represents a place a user has visited or wants to visit.
// It aligns with the SQL restaurants table.
type Restaurant struct {
	ID       int
	UserID   int
	Name     string
	Location string
	Notes    string
	Rating   int // 1-5 scale; 0 means unrated
	Created  time.Time
}

type RestaurantModelInterface interface {
	Insert(userID int, name, location, notes string, rating int) (int, error)
	Get(id int) (Restaurant, error)
	LatestByUser(userID int, sort string, dir string) ([]Restaurant, error)
}

// RestaurantModel wraps a sql.DB connection pool.
type RestaurantModel struct {
	DB *sql.DB
}

// Insert adds a new restaurant into the database.
func (m *RestaurantModel) Insert(userID int, name, location, notes string, rating int) (int, error) {
	stmt := `
			INSERT INTO restaurants (user_id, name, location, notes, rating, created)
			VALUES(?, ?, ?, ?, ?, UTC_TIMESTAMP())
			`

	result, err := m.DB.Exec(stmt, userID, name, location, notes, rating)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

// Get returns a specific restaurant by id.
func (m *RestaurantModel) Get(id int) (Restaurant, error) {
	stmt := `
			SELECT id, user_id, name, location, notes, rating, created FROM restaurants
			WHERE id = ?
			`

	row := m.DB.QueryRow(stmt, id)

	var r Restaurant
	err := row.Scan(&r.ID, &r.UserID, &r.Name, &r.Location, &r.Notes, &r.Rating, &r.Created)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Restaurant{}, ErrNoRecord
		}
		return Restaurant{}, err
	}

	return r, nil
}

// LatestByUser returns the most recently created restaurants for a user.
func (m *RestaurantModel) LatestByUser(userID int, sort string, dir string) ([]Restaurant, error) {
	// Whitelist allowed sort columns and directions to avoid SQL injection
	orderCol := "created"
	direction := "DESC"

	// When no sort is provided, use default ordering by created DESC ("normal" state)
	// Otherwise map to whitelisted columns
	if sort != "" {
		switch sort {
		case "rating":
			orderCol = "rating"
		case "created":
			orderCol = "created"
		case "name":
			orderCol = "name"
		case "location":
			orderCol = "location"
		default:
			orderCol = "created"
		}
	}

	// Direction handling: if dir is empty, keep default DESC; else map to ASC/DESC
	if dir != "" {
		switch dir {
		case "asc":
			direction = "ASC"
		case "desc":
			direction = "DESC"
		default:
			direction = "DESC"
		}
	}

	stmt := fmt.Sprintf(`
			SELECT id, user_id, name, location, notes, rating, created FROM restaurants
			WHERE user_id = ?
			ORDER BY %s %s LIMIT 10
			`, orderCol, direction)

	rows, err := m.DB.Query(stmt, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var restaurants []Restaurant
	for rows.Next() {
		var r Restaurant
		if err = rows.Scan(&r.ID, &r.UserID, &r.Name, &r.Location, &r.Notes, &r.Rating, &r.Created); err != nil {
			return nil, err
		}
		restaurants = append(restaurants, r)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return restaurants, nil
}
