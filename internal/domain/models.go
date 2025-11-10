package domain

import "time"

type User struct {
	ID       int64     `db:"id"`
	Email    string    `db:"email"`
	Password string    `db:"password_hash"`
	Created  time.Time `db:"created_at"`
}

type Document struct {
	ID          int64     `db:"id"`
	OwnerID     int64     `db:"owner_id"`
	Title       string    `db:"title"`
	Body        string    `db:"body"`
	Filename    *string   `db:"filename"`
	StorageName *string   `db:"storage_name"`
	MimeType    *string   `db:"mime_type"`
	IsPublic    bool      `db:"is_public"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}
