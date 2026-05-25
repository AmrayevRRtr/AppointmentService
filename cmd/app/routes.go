package main

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"
	"golang.org/x/time/rate"

	"QuickSlot/internal/handler"
	"QuickSlot/internal/middleware"
)

func registerRoutes(
	mux *http.ServeMux,
	auth *handler.AuthHandler,
	appointments *handler.AppointmentHandler,
	slots *handler.SlotHandler,
	orgs *handler.OrganizationHandler,
	emps *handler.EmployeeHandler,
	reviews *handler.ReviewHandler,
) {
	authMW := middleware.AuthMiddleware
	adminMW := middleware.AdminOnly

	mux.HandleFunc("GET /swagger/", httpSwagger.WrapHandler)

	// Auth
	mux.HandleFunc("POST /auth/register", auth.Register)
	mux.HandleFunc("POST /auth/login", auth.Login)
	mux.Handle("GET /auth/me", authMW(http.HandlerFunc(auth.Me)))

	// Organizations
	mux.HandleFunc("GET /organizations", orgs.List)
	mux.Handle("POST /organizations", authMW(http.HandlerFunc(orgs.Create)))
	mux.HandleFunc("GET /organizations/{id}", orgs.GetByID)
	mux.Handle("PUT /organizations/{id}", authMW(adminMW(http.HandlerFunc(orgs.Update))))
	mux.Handle("DELETE /organizations/{id}", authMW(adminMW(http.HandlerFunc(orgs.Delete))))

	// Employees (nested under organization for list/create)
	mux.HandleFunc("GET /organizations/{orgId}/employees", emps.ListByOrganization)
	mux.Handle("POST /organizations/{orgId}/employees", authMW(adminMW(http.HandlerFunc(emps.Create))))
	mux.HandleFunc("GET /employees/{id}", emps.GetByID)
	mux.Handle("PUT /employees/{id}", authMW(adminMW(http.HandlerFunc(emps.Update))))
	mux.Handle("DELETE /employees/{id}", authMW(adminMW(http.HandlerFunc(emps.Delete))))

	// Slots
	mux.Handle("POST /employees/{id}/slots", authMW(adminMW(http.HandlerFunc(slots.Generate))))
	mux.HandleFunc("GET /employees/{id}/slots", slots.ListAvailable)

	// Appointments
	mux.Handle("POST /appointments", authMW(http.HandlerFunc(appointments.Create)))
	mux.Handle("DELETE /appointments/{id}", authMW(http.HandlerFunc(appointments.Delete)))
	mux.Handle("GET /appointments", authMW(http.HandlerFunc(appointments.ListHistory)))

	// Reviews
	mux.HandleFunc("GET /organizations/{orgId}/reviews", reviews.ListByOrganization)
	mux.Handle("POST /organizations/{orgId}/reviews", authMW(http.HandlerFunc(reviews.Create)))
	mux.Handle("DELETE /reviews/{id}", authMW(http.HandlerFunc(reviews.Delete)))
}

func wrapMiddleware(mux http.Handler, rps rate.Limit, burst int) http.Handler {
	rateLimited := middleware.RateLimit(rps, burst)(mux)
	return middleware.LoggingMiddleware(middleware.CORSMiddleware(rateLimited))
}
