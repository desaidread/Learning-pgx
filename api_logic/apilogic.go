package api_logic

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	db_work "net-learning/simple_sql"
	"net/http"

	"github.com/jackc/pgx/v5"
)

type person struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func AddUser(w http.ResponseWriter, r *http.Request, ctx context.Context, conn *pgx.Conn) {
	raw_data, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("cannot read data from body: ", err)
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte("cannot read data: "))
		return
	}

	var data person
	err = json.Unmarshal(raw_data, &data)
	if err != nil {
		fmt.Println("cannot unmarshall data: ", err)
	}

	reqCtx := r.Context()
	name := data.Name
	email := data.Email
	db_work.InsertUser(reqCtx, conn, name, email)
	println("User ", name, " added")
	w.Write([]byte("User added"))
}

func UpdateUser(w http.ResponseWriter, r *http.Request, conn *pgx.Conn) {
	raw_data, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("cannot read data from body: ", err)
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte("cannot read data: "))
		return
	}

	var data person
	err = json.Unmarshal(raw_data, &data)
	if err != nil {
		fmt.Println("cannot unmarshall data: ", err)
	}

	reqCtx := r.Context()
	name := data.Name
	email := data.Email
	db_work.UpdateUser(reqCtx, conn, name, email)
	println("User ", name, " updated")
	w.Write([]byte("User updated"))
}

func DeleteUser(w http.ResponseWriter, r *http.Request, conn *pgx.Conn) {
	raw_data, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("cannot read data from body: ", err)
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte("cannot read data: "))
		return
	}

	var data person
	err = json.Unmarshal(raw_data, &data)
	if err != nil {
		fmt.Println("cannot unmarshall data: ", err)
	}

	reqCtx := r.Context()
	name := data.Name
	db_work.DeleteUser(reqCtx, conn, name)
	println("User ", name, " deleted")
	w.Write([]byte("User deleted"))
}
