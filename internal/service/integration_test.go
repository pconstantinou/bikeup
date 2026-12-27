package service_test

import (
	"context"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	bikeupv1 "github.com/const/bikeup/gen/go/bikeup/v1"
	"github.com/const/bikeup/internal/auth"
	"github.com/const/bikeup/internal/migrate"
	"github.com/const/bikeup/internal/rpcvalidate"
	"github.com/const/bikeup/internal/service"
	"github.com/const/bikeup/internal/store"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

const bufSize = 1024 * 1024

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}

func TestBikeMaintenanceFlow(t *testing.T) {
	client, cleanup := startTestServer(t)
	defer cleanup()

	ctx := context.Background()
	email := fmt.Sprintf("rider-%d@example.com", time.Now().UnixNano())
	session, err := client.auth.CreateAccount(ctx, &bikeupv1.CreateAccountRequest{
		Email:    email,
		Password: "password1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if session.GetToken() == "" {
		t.Fatal("expected token")
	}

	authCtx := withToken(ctx, session.GetToken())
	catalog, err := client.maint.ListRecommendedMaintenance(authCtx, &bikeupv1.ListRecommendedMaintenanceRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.GetItems()) < 10 {
		t.Fatalf("expected seeded catalog, got %d", len(catalog.GetItems()))
	}

	bike, err := client.bike.CreateBike(authCtx, &bikeupv1.CreateBikeRequest{
		Name:         "Road",
		Brand:        "Specialized",
		CurrentMiles: 8718.3,
	})
	if err != nil {
		t.Fatal(err)
	}

	var barID, waxID string
	for _, item := range catalog.GetItems() {
		switch item.GetComponent() {
		case "Bar tape":
			barID = item.GetId()
		case "Chain wax":
			waxID = item.GetId()
		}
	}
	if barID == "" || waxID == "" {
		t.Fatal("missing catalog ids")
	}

	if _, err := client.bike.PerformMaintenance(authCtx, &bikeupv1.PerformMaintenanceRequest{
		BikeId:      bike.GetId(),
		Miles:       6504.7,
		ComponentId: barID,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.bike.PerformMaintenance(authCtx, &bikeupv1.PerformMaintenanceRequest{
		BikeId:      bike.GetId(),
		Miles:       8718.3,
		ComponentId: waxID,
	}); err != nil {
		t.Fatal(err)
	}

	upcoming, err := client.bike.ListUpcomingMaintenanceForBike(authCtx, &bikeupv1.ListUpcomingMaintenanceForBikeRequest{BikeId: bike.GetId()})
	if err != nil {
		t.Fatal(err)
	}
	var bar *bikeupv1.UpcomingMaintenanceItem
	for _, item := range upcoming.GetItems() {
		if item.GetComponent() == "Bar tape" {
			bar = item
		}
	}
	if bar == nil || !bar.GetDue() || bar.GetAmountOverdue() != 213.6 {
		t.Fatalf("bar tape upcoming: %+v", bar)
	}

	history, err := client.bike.ListMaintenanceHistory(authCtx, &bikeupv1.ListMaintenanceHistoryRequest{BikeId: bike.GetId()})
	if err != nil {
		t.Fatal(err)
	}
	if len(history.GetEvents()) != 2 {
		t.Fatalf("history len %d", len(history.GetEvents()))
	}

	updated, err := client.bike.UpdateBike(authCtx, &bikeupv1.UpdateBikeRequest{
		BikeId: bike.GetId(),
		Name:   "Gravel",
		Brand:  "Salsa",
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.GetName() != "Gravel" || updated.GetBrand() != "Salsa" || updated.GetCurrentMiles() != 8718.3 {
		t.Fatalf("updated bike: %+v", updated)
	}

	listed, err := client.bike.ListBikes(authCtx, &bikeupv1.ListBikesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.GetBikes()) != 1 || listed.GetBikes()[0].GetName() != "Gravel" || listed.GetBikes()[0].GetBrand() != "Salsa" {
		t.Fatalf("listed bikes after update: %+v", listed.GetBikes())
	}

	if _, err := client.bike.ListBikes(ctx, &bikeupv1.ListBikesRequest{}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected unauthenticated, got %v", err)
	}
}

func TestRejectsInvalidInput(t *testing.T) {
	client, cleanup := startTestServer(t)
	defer cleanup()
	ctx := context.Background()

	if _, err := client.auth.CreateAccount(ctx, &bikeupv1.CreateAccountRequest{
		Email:    "not-an-email",
		Password: "password1",
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected invalid email, got %v", err)
	}

	email := fmt.Sprintf("validate-%d@example.com", time.Now().UnixNano())
	session, err := client.auth.CreateAccount(ctx, &bikeupv1.CreateAccountRequest{
		Email:    email,
		Password: "password1",
	})
	if err != nil {
		t.Fatal(err)
	}
	authCtx := withToken(ctx, session.GetToken())
	if _, err := client.bike.CreateBike(authCtx, &bikeupv1.CreateBikeRequest{
		Name:         "Road<script>",
		Brand:        "Specialized",
		CurrentMiles: 10,
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected invalid bike name, got %v", err)
	}
	bike, err := client.bike.CreateBike(authCtx, &bikeupv1.CreateBikeRequest{
		Name:         "Road",
		Brand:        "Specialized",
		CurrentMiles: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.bike.UpdateBike(authCtx, &bikeupv1.UpdateBikeRequest{
		BikeId: bike.GetId(),
		Name:   "Road<script>",
		Brand:  "Specialized",
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected invalid bike update name, got %v", err)
	}
	if _, err := client.bike.UpdateBike(ctx, &bikeupv1.UpdateBikeRequest{
		BikeId: bike.GetId(),
		Name:   "Gravel",
		Brand:  "Salsa",
	}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected unauthenticated bike update, got %v", err)
	}
	otherEmail := fmt.Sprintf("other-%d@example.com", time.Now().UnixNano())
	other, err := client.auth.CreateAccount(ctx, &bikeupv1.CreateAccountRequest{
		Email:    otherEmail,
		Password: "password1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.bike.UpdateBike(withToken(ctx, other.GetToken()), &bikeupv1.UpdateBikeRequest{
		BikeId: bike.GetId(),
		Name:   "Stolen",
		Brand:  "Other",
	}); status.Code(err) != codes.NotFound {
		t.Fatalf("expected other rider bike update to fail, got %v", err)
	}
	if _, err := client.maint.RecommendedMaintenance(authCtx, &bikeupv1.RecommendedMaintenanceRequest{
		Component:      "Chain wax",
		MilesFrequency: 0,
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected invalid frequency, got %v", err)
	}
}

func TestLoginAndGoogleDev(t *testing.T) {
	client, cleanup := startTestServer(t)
	defer cleanup()
	ctx := context.Background()

	email := fmt.Sprintf("login-%d@example.com", time.Now().UnixNano())
	if _, err := client.auth.CreateAccount(ctx, &bikeupv1.CreateAccountRequest{Email: email, Password: "password1"}); err != nil {
		t.Fatal(err)
	}
	session, err := client.auth.Login(ctx, &bikeupv1.LoginRequest{Email: email, Password: "password1"})
	if err != nil {
		t.Fatal(err)
	}
	if session.GetUser().GetEmail() != email {
		t.Fatalf("email %s", session.GetUser().GetEmail())
	}

	googleEmail := fmt.Sprintf("google-%d@example.com", time.Now().UnixNano())
	gSession, err := client.auth.LoginWithGoogle(ctx, &bikeupv1.LoginWithGoogleRequest{IdToken: "dev:" + googleEmail})
	if err != nil {
		t.Fatal(err)
	}
	if gSession.GetUser().GetEmail() != googleEmail {
		t.Fatalf("google email %s", gSession.GetUser().GetEmail())
	}
}

func TestGetAccount(t *testing.T) {
	client, cleanup := startTestServer(t)
	defer cleanup()

	ctx := context.Background()
	email := fmt.Sprintf("account-%d@example.com", time.Now().UnixNano())
	session, err := client.auth.CreateAccount(ctx, &bikeupv1.CreateAccountRequest{
		Email:    email,
		Password: "password1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if session.GetUser().GetCreatedAt() == "" {
		t.Fatal("expected created_at on the session user")
	}

	if _, err := client.auth.GetAccount(ctx, &bikeupv1.GetAccountRequest{}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected unauthenticated GetAccount, got %v", err)
	}

	account, err := client.auth.GetAccount(withToken(ctx, session.GetToken()), &bikeupv1.GetAccountRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if account.GetId() != session.GetUser().GetId() {
		t.Fatalf("account id %s", account.GetId())
	}
	if account.GetEmail() != email {
		t.Fatalf("account email %s", account.GetEmail())
	}
	if _, err := time.Parse(time.RFC3339, account.GetCreatedAt()); err != nil {
		t.Fatalf("created_at %q: %v", account.GetCreatedAt(), err)
	}
}

type testClient struct {
	auth  bikeupv1.AuthServiceClient
	bike  bikeupv1.BikeServiceClient
	maint bikeupv1.MaintenanceServiceClient
}

func startTestServer(t *testing.T) (*testClient, func()) {
	t.Helper()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL is not set")
	}
	migrations := os.Getenv("MIGRATIONS_PATH")
	if migrations == "" {
		migrations = findMigrations(t)
	}
	if err := migrate.Up(dbURL, migrations); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	ctx := context.Background()
	st, err := store.Connect(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}

	tokens := auth.NewTokenService("test-secret", time.Hour)
	validator, err := rpcvalidate.NewValidator()
	if err != nil {
		t.Fatal(err)
	}
	lis := bufconn.Listen(bufSize)
	server := grpc.NewServer(grpc.ChainUnaryInterceptor(
		auth.UnaryInterceptor(tokens),
		rpcvalidate.UnaryInterceptor(validator),
	))
	bikeupv1.RegisterAuthServiceServer(server, service.NewAuthServer(st, tokens, auth.NewGoogleVerifier("", true)))
	bikeupv1.RegisterBikeServiceServer(server, service.NewBikeServer(st))
	bikeupv1.RegisterMaintenanceServiceServer(server, service.NewMaintenanceServer(st))
	go func() { _ = server.Serve(lis) }()

	conn, err := grpc.NewClient("passthrough://bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}

	cleanup := func() {
		_ = conn.Close()
		server.Stop()
		st.Close()
	}
	return &testClient{
		auth:  bikeupv1.NewAuthServiceClient(conn),
		bike:  bikeupv1.NewBikeServiceClient(conn),
		maint: bikeupv1.NewMaintenanceServiceClient(conn),
	}, cleanup
}

func withToken(ctx context.Context, token string) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
}

func findMigrations(t *testing.T) string {
	t.Helper()
	candidates := []string{"migrations", "../../migrations"}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	t.Fatal("migrations directory not found")
	return ""
}
