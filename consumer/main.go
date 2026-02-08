package main

import (
	"context"
	"encoding/json"
	"log"

	"github.com/jackc/pgx/v5"
	amqp "github.com/rabbitmq/amqp091-go"
)

type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

func main() {
	ctx := context.Background()

	db, err := pgx.Connect(ctx,
		"postgres://postgres:postgres@postgres:5432/pubsub")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close(ctx)

	conn, _ := amqp.Dial("amqp://guest:guest@rabbitmq:5672/")
	ch, _ := conn.Channel()

	ch.ExchangeDeclare(
		"user.events",
		"fanout",
		true,
		false,
		false,
		false,
		nil,
	)

	q, _ := ch.QueueDeclare(
		"user.queue", // 👈 nama tetap
		true,         // durable
		false,        // auto-delete ❌
		false,        // exclusive ❌
		false,
		nil,
	)

	ch.QueueBind(q.Name, "", "user.events", false, nil)

	msgs, _ := ch.Consume(
		q.Name,
		"",
		false, // 👈 manual ack (best practice)
		false,
		false,
		false,
		nil,
	)

	log.Println("Consumer waiting user messages...")

	for msg := range msgs {
		var user User
		if err := json.Unmarshal(msg.Body, &user); err != nil {
			log.Println("invalid json:", err)
			msg.Nack(false, false)
			continue
		}

		_, err := db.Exec(ctx,
			`INSERT INTO users(id, name, email, age)
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (email) DO NOTHING`,
			user.ID, user.Name, user.Email, user.Age,
		)

		if err != nil {
			log.Println("db error:", err)
			msg.Nack(false, true) // retry
			continue
		}

		msg.Ack(false)
		log.Println("Inserted user:", user.Email)
	}
}
