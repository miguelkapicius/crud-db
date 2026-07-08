package users

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/miguelkapicius/crud-go/application"
)

type Response struct {
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

func sendJSON(w http.ResponseWriter, resp Response, status int) {
	w.Header().Set("Content-Type", "application/json")
	data, err := json.Marshal(resp)
	if err != nil {
		slog.Error("erro ao fazer marshal de json", "error", err)
		sendJSON(w, Response{Error: "something went wrong"}, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		slog.Error("erro ao enviar resposta", "error", err)
	}

}

func FindAll(repo Repository) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		users, err := repo.FindAll(r.Context())
		if err != nil {
			fmt.Println(err)
		}
		sendJSON(w, Response{Data: users}, http.StatusOK)
	}
}

func FindById(repo Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := uuid.Parse(idStr)

		if err != nil {
			sendJSON(w, Response{Error: "failed to parse id"}, http.StatusBadRequest)
			return
		}

		user, err := repo.FindByID(r.Context(), id)

		if err != nil {
			sendJSON(w, Response{Error: "user not found"}, http.StatusNotFound)
			return
		}

		sendJSON(w, Response{Data: user}, http.StatusOK)
	}
}

func Insert(repo Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		var body application.User

		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			sendJSON(w, Response{Error: "body failed"}, http.StatusUnprocessableEntity)
			return
		}

		id := uuid.New()
		body.ID = id

		err := repo.Insert(r.Context(), body)

		if err != nil {
			sendJSON(w, Response{Error: "something went wrong"}, http.StatusBadRequest)
			return
		}

		sendJSON(w, Response{Data: body}, http.StatusCreated)
	}
}

func Update(repo Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := uuid.Parse(idStr)
		var body application.User

		if err != nil {
			sendJSON(w, Response{Error: "failed to parse id"}, http.StatusBadRequest)
			return
		}

		if _, err := repo.FindByID(r.Context(), id); err != nil {
			sendJSON(w, Response{Error: "user not found"}, http.StatusNotFound)
			return
		}

		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			sendJSON(w, Response{Error: "body failed"}, http.StatusUnprocessableEntity)
			return
		}

		user := application.User{
			FirstName: body.FirstName,
			LastName:  body.LastName,
			Biography: body.Biography,
		}

		err = repo.Update(r.Context(), id, user)

		if err != nil {
			sendJSON(w, Response{Error: "Update failed."}, http.StatusUnprocessableEntity)
			return
		}

		sendJSON(w, Response{Data: body}, http.StatusOK)
	}
}

func Delete(repo Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := uuid.Parse(idStr)

		if err != nil {
			sendJSON(w, Response{Error: "failed to parse id"}, http.StatusBadRequest)
			return
		}

		err = repo.Delete(r.Context(), id)

		if err != nil {
			sendJSON(w, Response{Error: "user not found"}, http.StatusNotFound)
			return
		}

		sendJSON(w, Response{Data: "User deleted"}, http.StatusOK)

	}
}
