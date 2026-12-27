package rpcvalidate_test

import (
	"testing"

	bikeupv1 "github.com/const/bikeup/gen/go/bikeup/v1"
	"github.com/const/bikeup/internal/rpcvalidate"
)

func TestCreateAccountRules(t *testing.T) {
	validator, err := rpcvalidate.NewValidator()
	if err != nil {
		t.Fatal(err)
	}

	if err := validator.Validate(&bikeupv1.CreateAccountRequest{
		Email:    "rider@example.com",
		Password: "password1",
	}); err != nil {
		t.Fatalf("valid account: %v", err)
	}

	if err := validator.Validate(&bikeupv1.CreateAccountRequest{
		Email:    "not-an-email",
		Password: "password1",
	}); err == nil {
		t.Fatal("expected invalid email to fail")
	}

	if err := validator.Validate(&bikeupv1.CreateAccountRequest{
		Email:    "rider@example.com",
		Password: "short",
	}); err == nil {
		t.Fatal("expected short password to fail")
	}
}

func TestGoogleDevTokenAndJWT(t *testing.T) {
	validator, err := rpcvalidate.NewValidator()
	if err != nil {
		t.Fatal(err)
	}
	if err := validator.Validate(&bikeupv1.LoginWithGoogleRequest{
		IdToken: "dev:google-rider@example.com",
	}); err != nil {
		t.Fatalf("dev token: %v", err)
	}
	if err := validator.Validate(&bikeupv1.LoginWithGoogleRequest{
		IdToken: "aaa.bbb.ccc",
	}); err != nil {
		t.Fatalf("jwt-shaped token: %v", err)
	}
	if err := validator.Validate(&bikeupv1.LoginWithGoogleRequest{
		IdToken: "not-a-token",
	}); err == nil {
		t.Fatal("expected malformed google token to fail")
	}
}

func TestBikeAndCatalogRules(t *testing.T) {
	validator, err := rpcvalidate.NewValidator()
	if err != nil {
		t.Fatal(err)
	}

	if err := validator.Validate(&bikeupv1.CreateBikeRequest{
		Name:         "Road",
		Brand:        "Specialized",
		CurrentMiles: 8718.3,
	}); err != nil {
		t.Fatalf("valid bike: %v", err)
	}
	if err := validator.Validate(&bikeupv1.CreateBikeRequest{
		Name:         "Road<script>",
		Brand:        "Specialized",
		CurrentMiles: 10,
	}); err == nil {
		t.Fatal("expected invalid bike name to fail")
	}
	if err := validator.Validate(&bikeupv1.CreateBikeRequest{
		Name:         "Road",
		Brand:        "Specialized",
		CurrentMiles: -1,
	}); err == nil {
		t.Fatal("expected negative miles to fail")
	}

	if err := validator.Validate(&bikeupv1.RecommendedMaintenanceRequest{
		Component:      "Chain wax",
		MilesFrequency: 400,
	}); err != nil {
		t.Fatalf("valid catalog item: %v", err)
	}
	if err := validator.Validate(&bikeupv1.RecommendedMaintenanceRequest{
		Component:      "Chain wax",
		MilesFrequency: 0,
	}); err == nil {
		t.Fatal("expected zero frequency to fail")
	}

	bikeID := "40b3a5b0-5565-4b8f-846e-2edcf543aba1"
	componentID := "77ae95d1-8427-4f18-8dec-8b4e27f96cfb"
	date := "2026-11-01"
	if err := validator.Validate(&bikeupv1.PerformMaintenanceRequest{
		BikeId:      bikeID,
		ComponentId: componentID,
		Miles:       6504.7,
		PerformedAt: &date,
	}); err != nil {
		t.Fatalf("valid maintenance: %v", err)
	}
	badDate := "11/01/2026"
	if err := validator.Validate(&bikeupv1.PerformMaintenanceRequest{
		BikeId:      bikeID,
		ComponentId: componentID,
		Miles:       6504.7,
		PerformedAt: &badDate,
	}); err == nil {
		t.Fatal("expected invalid performed_at to fail")
	}
	if err := validator.Validate(&bikeupv1.UpdateMileageRequest{
		BikeId: "not-a-uuid",
		Miles:  100,
	}); err == nil {
		t.Fatal("expected invalid bike id to fail")
	}
	if err := validator.Validate(&bikeupv1.UpdateBikeRequest{
		BikeId: bikeID,
		Name:   "Gravel",
		Brand:  "Salsa",
	}); err != nil {
		t.Fatalf("valid bike update: %v", err)
	}
	if err := validator.Validate(&bikeupv1.UpdateBikeRequest{
		BikeId: bikeID,
		Name:   "Road<script>",
		Brand:  "Specialized",
	}); err == nil {
		t.Fatal("expected invalid bike update name to fail")
	}
	if err := validator.Validate(&bikeupv1.UpdateBikeRequest{
		BikeId: "not-a-uuid",
		Name:   "Road",
		Brand:  "Specialized",
	}); err == nil {
		t.Fatal("expected invalid bike update id to fail")
	}
}
