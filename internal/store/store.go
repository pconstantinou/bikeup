package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/const/bikeup/internal/store/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

type Store struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

func Connect(ctx context.Context, databaseURL string) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool, q: db.New(pool)}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) Pool() *pgxpool.Pool {
	return s.pool
}

type User struct {
	ID           string
	Email        string
	PasswordHash *string
	GoogleSub    *string
	CreatedAt    time.Time
}

type Bike struct {
	ID           string
	OwnerID      string
	Name         string
	Brand        string
	CurrentMiles float64
}

type CatalogItem struct {
	ID             string
	OwnerID        string
	Component      string
	MilesFrequency float64
}

type Event struct {
	ID             string
	BikeID         string
	ComponentID    string
	Component      string
	Miles          float64
	MilesFrequency float64
	PerformedAt    *time.Time
	CreatedAt      time.Time
}

func (s *Store) CreateUser(ctx context.Context, email string, passwordHash *string, googleSub *string) (*User, error) {
	row, err := s.q.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: passwordHash,
		GoogleSub:    googleSub,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return userFrom(row.ID, row.Email, row.PasswordHash, row.GoogleSub, row.CreatedAt), nil
}

func (s *Store) UserByEmail(ctx context.Context, email string) (*User, error) {
	row, err := s.q.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, mapNoRows(err)
	}
	return userFrom(row.ID, row.Email, row.PasswordHash, row.GoogleSub, row.CreatedAt), nil
}

func (s *Store) UserByGoogleSub(ctx context.Context, sub string) (*User, error) {
	row, err := s.q.GetUserByGoogleSub(ctx, &sub)
	if err != nil {
		return nil, mapNoRows(err)
	}
	return userFrom(row.ID, row.Email, row.PasswordHash, row.GoogleSub, row.CreatedAt), nil
}

func (s *Store) UserByID(ctx context.Context, id string) (*User, error) {
	row, err := s.q.GetUserByID(ctx, id)
	if err != nil {
		return nil, mapNoRows(err)
	}
	return userFrom(row.ID, row.Email, row.PasswordHash, row.GoogleSub, row.CreatedAt), nil
}

func (s *Store) AttachGoogleSub(ctx context.Context, userID, sub string) error {
	n, err := s.q.AttachGoogleSub(ctx, db.AttachGoogleSubParams{ID: userID, GoogleSub: &sub})
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) CreateBike(ctx context.Context, ownerID, name, brand string, miles float64) (*Bike, error) {
	row, err := s.q.CreateBike(ctx, db.CreateBikeParams{
		OwnerID:      ownerID,
		Name:         name,
		Brand:        brand,
		CurrentMiles: miles,
	})
	if err != nil {
		return nil, err
	}
	return bikeFrom(row.ID, row.OwnerID, row.Name, row.Brand, row.CurrentMiles), nil
}

func (s *Store) BikeForOwner(ctx context.Context, ownerID, bikeID string) (*Bike, error) {
	row, err := s.q.GetBikeForOwner(ctx, db.GetBikeForOwnerParams{ID: bikeID, OwnerID: ownerID})
	if err != nil {
		return nil, mapNoRows(err)
	}
	return bikeFrom(row.ID, row.OwnerID, row.Name, row.Brand, row.CurrentMiles), nil
}

func (s *Store) ListBikes(ctx context.Context, ownerID string) ([]Bike, error) {
	rows, err := s.q.ListBikes(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	bikes := make([]Bike, 0, len(rows))
	for _, row := range rows {
		bikes = append(bikes, *bikeFrom(row.ID, row.OwnerID, row.Name, row.Brand, row.CurrentMiles))
	}
	return bikes, nil
}

func (s *Store) UpdateBike(ctx context.Context, ownerID, bikeID, name, brand string) (*Bike, error) {
	row, err := s.q.UpdateBike(ctx, db.UpdateBikeParams{
		ID:      bikeID,
		OwnerID: ownerID,
		Name:    name,
		Brand:   brand,
	})
	if err != nil {
		return nil, mapNoRows(err)
	}
	return bikeFrom(row.ID, row.OwnerID, row.Name, row.Brand, row.CurrentMiles), nil
}

func (s *Store) UpdateMileage(ctx context.Context, ownerID, bikeID string, miles float64) (*Bike, error) {
	row, err := s.q.UpdateMileage(ctx, db.UpdateMileageParams{
		ID:           bikeID,
		OwnerID:      ownerID,
		CurrentMiles: miles,
	})
	if err != nil {
		return nil, mapNoRows(err)
	}
	return bikeFrom(row.ID, row.OwnerID, row.Name, row.Brand, row.CurrentMiles), nil
}

func (s *Store) UpsertCatalogItem(ctx context.Context, ownerID, component string, freq float64) (*CatalogItem, error) {
	row, err := s.q.UpsertCatalogItem(ctx, db.UpsertCatalogItemParams{
		OwnerID:        ownerID,
		Component:      component,
		MilesFrequency: freq,
	})
	if err != nil {
		return nil, err
	}
	return catalogFrom(row.ID, row.OwnerID, row.Component, row.MilesFrequency), nil
}

func (s *Store) ListCatalog(ctx context.Context, ownerID string) ([]CatalogItem, error) {
	rows, err := s.q.ListCatalog(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	items := make([]CatalogItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, *catalogFrom(row.ID, row.OwnerID, row.Component, row.MilesFrequency))
	}
	return items, nil
}

func (s *Store) CatalogItemForOwner(ctx context.Context, ownerID, componentID string) (*CatalogItem, error) {
	row, err := s.q.GetCatalogItemForOwner(ctx, db.GetCatalogItemForOwnerParams{ID: componentID, OwnerID: ownerID})
	if err != nil {
		return nil, mapNoRows(err)
	}
	return catalogFrom(row.ID, row.OwnerID, row.Component, row.MilesFrequency), nil
}

func (s *Store) InsertEvent(ctx context.Context, bikeID, componentID string, miles float64, performedAt time.Time) (*Event, error) {
	row, err := s.q.InsertEvent(ctx, db.InsertEventParams{
		BikeID:      bikeID,
		ComponentID: componentID,
		Miles:       miles,
		PerformedAt: &performedAt,
	})
	if err != nil {
		return nil, err
	}
	return &Event{
		ID:          row.ID,
		BikeID:      row.BikeID,
		ComponentID: row.ComponentID,
		Miles:       row.Miles,
		PerformedAt: row.PerformedAt,
		CreatedAt:   row.CreatedAt,
	}, nil
}

func (s *Store) ListHistory(ctx context.Context, bikeID string) ([]Event, error) {
	rows, err := s.q.ListHistory(ctx, bikeID)
	if err != nil {
		return nil, err
	}
	events := make([]Event, 0, len(rows))
	for _, row := range rows {
		events = append(events, Event{
			ID:             row.ID,
			BikeID:         row.BikeID,
			ComponentID:    row.ComponentID,
			Component:      row.Component,
			Miles:          row.Miles,
			MilesFrequency: row.MilesFrequency,
			PerformedAt:    row.PerformedAt,
			CreatedAt:      row.CreatedAt,
		})
	}
	return events, nil
}

func (s *Store) LatestEvents(ctx context.Context, bikeID string) (map[string]Event, error) {
	rows, err := s.q.LatestEvents(ctx, bikeID)
	if err != nil {
		return nil, err
	}
	out := map[string]Event{}
	for _, row := range rows {
		out[row.ComponentID] = Event{
			ID:             row.ID,
			BikeID:         row.BikeID,
			ComponentID:    row.ComponentID,
			Component:      row.Component,
			Miles:          row.Miles,
			MilesFrequency: row.MilesFrequency,
			PerformedAt:    row.PerformedAt,
			CreatedAt:      row.CreatedAt,
		}
	}
	return out, nil
}

func userFrom(id, email string, passwordHash, googleSub *string, createdAt time.Time) *User {
	return &User{ID: id, Email: email, PasswordHash: passwordHash, GoogleSub: googleSub, CreatedAt: createdAt}
}

func bikeFrom(id, ownerID, name, brand string, miles float64) *Bike {
	return &Bike{ID: id, OwnerID: ownerID, Name: name, Brand: brand, CurrentMiles: miles}
}

func catalogFrom(id, ownerID, component string, freq float64) *CatalogItem {
	return &CatalogItem{ID: id, OwnerID: ownerID, Component: component, MilesFrequency: freq}
}

func mapNoRows(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func isUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	return errors.As(err, &pgErr) && pgErr.SQLState() == "23505"
}

func Wrap(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("store: %w", err)
}
