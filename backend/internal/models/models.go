package models

import "time"

type User struct {
	ID                  int64     `json:"id"`
	FullName            string    `json:"full_name"`
	Contact             string    `json:"contact"`
	PasswordHash        string    `json:"-"`
	Role                string    `json:"role"`
	RegisteredByAdminID *int64    `json:"registered_by_admin_id,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
}

type PlaceImage struct {
	ID            int64   `json:"id"`
	PlaceID       int64   `json:"place_id"`
	ImageURL      string  `json:"image_url"`
	ParallaxSpeed float64 `json:"parallax_speed"`
	SortOrder     int     `json:"sort_order"`
}

type Place struct {
	ID             int64        `json:"id"`
	Name           string       `json:"name"`
	Description    string       `json:"description"`
	Price          float64      `json:"price"`
	Address        string       `json:"address"`
	Latitude       float64      `json:"latitude"`
	Longitude      float64      `json:"longitude"`
	IsCentral      bool         `json:"is_central"`
	BookingEnabled bool         `json:"booking_enabled"`
	Status         string       `json:"status"`
	Amenities      string       `json:"amenities"`
	Capacity       int          `json:"capacity"`
	DistanceKM     *float64     `json:"distance_km,omitempty"`
	Images         []PlaceImage `json:"images,omitempty"`
	CreatedAt      time.Time    `json:"created_at"`
}

type Agreement struct {
	ID                int64      `json:"id"`
	BookingID         int64      `json:"booking_id"`
	Terms             string     `json:"terms"`
	UserAccepted      bool       `json:"user_accepted"`
	AcceptedAt        *time.Time `json:"accepted_at,omitempty"`
	ActualArrivalAt   *time.Time `json:"actual_arrival_at,omitempty"`
	ActualDepartureAt *time.Time `json:"actual_departure_at,omitempty"`
}

type Booking struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	UserName   string     `json:"user_name,omitempty"`
	PlaceID    int64      `json:"place_id"`
	PlaceName  string     `json:"place_name,omitempty"`
	PlaceAddr  string     `json:"place_address,omitempty"`
	CheckInAt  time.Time  `json:"check_in_at"`
	CheckOutAt time.Time  `json:"check_out_at"`
	Status     string     `json:"status"`
	Agreement  *Agreement `json:"agreement,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

type ChatRoom struct {
	ID                 int64     `json:"id"`
	UserID             int64     `json:"user_id"`
	UserName           string    `json:"user_name,omitempty"`
	UserContact        string    `json:"user_contact,omitempty"`
	AdminID            *int64    `json:"admin_id,omitempty"`
	AdminName          string    `json:"admin_name,omitempty"`
	UserNeedsSummary   string    `json:"user_needs_summary"`
	RecommendedPlaceID *int64    `json:"recommended_place_id,omitempty"`
	RecommendedPlace   *Place    `json:"recommended_place,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

type Message struct {
	ID         int64     `json:"id"`
	RoomID     int64     `json:"room_id"`
	SenderID   int64     `json:"sender_id"`
	SenderName string    `json:"sender_name,omitempty"`
	SenderRole string    `json:"sender_role,omitempty"`
	Content    string    `json:"content"`
	SentAt     time.Time `json:"sent_at"`
}
