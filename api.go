package main

import (
	"bank-api/helper"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func WriteJSON(writer http.ResponseWriter, status int, v any) error {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	return json.NewEncoder(writer).Encode(v)
}

type APIServer struct {
	listenAddr string
}

func NewAPIServer(listenAddr string) *APIServer {
	return &APIServer{
		listenAddr: listenAddr,
	}
}

type apiFunc func(http.ResponseWriter, *http.Request) error

type APIError struct {
	Error string
}

func makeHTTPHandleFunc(f apiFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if err := f(writer, request); err != nil {
			WriteJSON(writer, http.StatusBadRequest, APIError{
				Error: err.Error(),
			})
		}
	}
}

func (s *APIServer) Run() {
	router := mux.NewRouter()
	router.HandleFunc("/account", makeHTTPHandleFunc(s.handleAccount))
	router.HandleFunc("/account/{id}", makeHTTPHandleFunc(s.handleGetAccount))

	log.Println("Server running on port ", s.listenAddr)

	err := http.ListenAndServe(s.listenAddr, router)
	helper.PanicIfError(err)
}

func (s *APIServer) handleAccount(writer http.ResponseWriter, request *http.Request) error {
	switch request.Method {
	case http.MethodGet:
		return s.handleGetAccount(writer, request)
	case http.MethodPost:
		return s.handleCreateAccount(writer, request)
	case http.MethodDelete:
		return s.handleDeleteAccount(writer, request)
	default:
		return fmt.Errorf("method not allowed %s", request.Method)
	}
}

func (s *APIServer) handleGetAccount(writer http.ResponseWriter, request *http.Request) error {
	account := NewAccount("Anas", "Walyullah")

	return WriteJSON(writer, http.StatusOK, account)
}

func (s *APIServer) handleCreateAccount(writer http.ResponseWriter, request *http.Request) error {
	id := mux.Vars(request)["id"]
	fmt.Println(id)
	return WriteJSON(writer, http.StatusOK, &Account{})
}

func (s *APIServer) handleDeleteAccount(writer http.ResponseWriter, request *http.Request) error {
	return nil
}

func (s *APIServer) handleTransfer(writer http.ResponseWriter, request *http.Request) error {
	return nil
}
