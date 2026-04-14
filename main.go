package main

import (
	"context"
	"fmt"
	"net-learning/api_logic"
	"net-learning/simple_connection"
	"net-learning/simple_sql"
	"net/http"
)

func main() {
	ctx := context.Background()

	conn, err := simple_connection.CheckConnection(ctx)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)

	db_work.CreateTable(ctx, conn)

	http.HandleFunc("/add", func(w http.ResponseWriter, r *http.Request) {
		api_logic.AddUser(w, r, ctx, conn)
	})

	http.HandleFunc("/update", func(w http.ResponseWriter, r *http.Request) {
		api_logic.UpdateUser(w, r, conn)
	})
	fmt.Println("Server is listening")
	http.ListenAndServe(":8080", nil)

}
