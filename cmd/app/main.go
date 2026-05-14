package main

import (
	"fmt"
	"net/http"

	_ "github.com/kama2345621/subscriptions-service/docs"
	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"

	"github.com/kama2345621/subscriptions-service/internal/database"
	"github.com/kama2345621/subscriptions-service/internal/handler"
	"github.com/kama2345621/subscriptions-service/internal/repository"
	"github.com/kama2345621/subscriptions-service/internal/service"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file")
	}

	db, err := database.NewDatabase()
	if err != nil {
		panic(err)
	}

	defer db.Close()

	fmt.Println("Database connected")

	subscriptionRepo := repository.NewSubscriptionRepository(db)

	subscriptionService := service.NewSubscriptionService(subscriptionRepo)

	subscriptionHandler := handler.NewSubscriptionHandler(subscriptionService)

	r := chi.NewRouter()

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Server is running"))
	})

	r.Post("/subscriptions", subscriptionHandler.CreateSubscription)

	r.Get("/subscriptions", subscriptionHandler.GetSubscriptions)

	r.Get("/subscriptions/total", subscriptionHandler.GetTotalCost)

	r.Get("/subscriptions/{id}", subscriptionHandler.GetSubscriptionByID)

	r.Put("/subscriptions/{id}", subscriptionHandler.UpdateSubscription)

	r.Put("/subscriptions/{id}", subscriptionHandler.UpdateSubscriptionByID)

	r.Delete("/subscriptions/{id}", subscriptionHandler.DeleteSubscription)

	r.Delete("/subscriptions/{id}", subscriptionHandler.DeleteSubscription)

	r.Delete("/subscriptions/{id}", subscriptionHandler.DeleteSubscriptionByID)

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	fmt.Println("Server started on port 8080")

	http.ListenAndServe(":8080", r)
}
