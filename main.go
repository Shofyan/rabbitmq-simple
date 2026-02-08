package main

import (
	"encoding/json"
	"log"
	"net/http"

	amqp "github.com/rabbitmq/amqp091-go"
)

type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

func main() {
	conn, err := amqp.Dial("amqp://guest:guest@rabbitmq:5672/")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	ch, _ := conn.Channel()
	defer ch.Close()

	ch.ExchangeDeclare(
		"user.events",
		"fanout",
		true,
		false,
		false,
		false,
		nil,
	)

	http.HandleFunc("/publish-user", func(w http.ResponseWriter, r *http.Request) {
		user := User{
			ID:    r.URL.Query().Get("id"),
			Name:  r.URL.Query().Get("name"),
			Email: r.URL.Query().Get("email"),
			Age:   32,
		}

		body, _ := json.Marshal(user)

		err := ch.Publish(
			"user.events",
			"",
			false,
			false,
			amqp.Publishing{
				ContentType: "application/json",
				Body:        body,
			},
		)

		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		w.Write([]byte("user published"))
	})

	log.Println("Producer running :8080")
	http.ListenAndServe(":8080", nil)
}
