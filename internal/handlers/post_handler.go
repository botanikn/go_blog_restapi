package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/botanikn/go_blog_restapi/internal/clients/sso/grpc"
	"github.com/botanikn/go_blog_restapi/internal/services"
	"github.com/gorilla/mux"
)

type CreatePostRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func (router *Router) CreatePostHandler(client *grpc.Client, appId int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		token, err := router.getToken(r.Header.Get("Authorization"))
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}

		var req CreatePostRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid request body"})
			return
		}

		createPostResult, err := router.post.Post(r.Context(), client, req.Title, req.Content, appId, token)
		if err != nil {
			statusCode := http.StatusInternalServerError
			if errors.Is(err, services.ErrorPermissionDenied) {
				statusCode = http.StatusForbidden
			}
			if errors.Is(err, services.ErrorTokenExpired) {
				statusCode = http.StatusUnauthorized
			}
			w.WriteHeader(statusCode)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}

		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(CreatedResponse{ID: createPostResult}); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
	}
}

func (router *Router) GetAllPostsHandler(client *grpc.Client, appId int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		token, err := router.getToken(r.Header.Get("Authorization"))
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}

		posts, err := router.post.GetAll(r.Context(), client, appId, token)
		if err != nil {
			statusCode := http.StatusInternalServerError
			if errors.Is(err, services.ErrorPermissionDenied) {
				statusCode = http.StatusForbidden
			}
			if errors.Is(err, services.ErrorTokenExpired) {
				statusCode = http.StatusUnauthorized
			}
			w.WriteHeader(statusCode)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}

		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(posts); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
	}
}

func (router *Router) GetUserPostsHandler(client *grpc.Client, appId int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		token, err := router.getToken(r.Header.Get("Authorization"))
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}

		vars := mux.Vars(r)
		idStr, ok := vars["author_id"]
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "missing author ID"})
			return
		}
		authorID, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid author ID"})
			return
		}

		posts, err := router.post.GetPostsByAuthorID(r.Context(), client, authorID, appId, token)
		if err != nil {
			statusCode := http.StatusInternalServerError
			if errors.Is(err, services.ErrorPermissionDenied) {
				statusCode = http.StatusForbidden
			}
			if errors.Is(err, services.ErrorTokenExpired) {
				statusCode = http.StatusUnauthorized
			}
			w.WriteHeader(statusCode)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}

		if err := json.NewEncoder(w).Encode(posts); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
	}
}

func (router *Router) UpdatePostHandler(client *grpc.Client, appId int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		token, err := router.getToken(r.Header.Get("Authorization"))
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}

		vars := mux.Vars(r)
		idStr, ok := vars["id"]
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "missing post ID"})
			return
		}
		postID, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid post ID"})
			return
		}

		var req CreatePostRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid request body"})
			return
		}

		err = router.post.UpdatePost(r.Context(), client, postID, req.Title, req.Content, appId, token)

		if err != nil {
			statusCode := http.StatusInternalServerError
			if errors.Is(err, services.ErrorPermissionDenied) {
				statusCode = http.StatusForbidden
			}
			if errors.Is(err, services.ErrorTokenExpired) {
				statusCode = http.StatusUnauthorized
			}
			w.WriteHeader(statusCode)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}

		if err := json.NewEncoder(w).Encode("success"); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
	}
}

func (router *Router) DeletePostHandler(client *grpc.Client, appId int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		token, err := router.getToken(r.Header.Get("Authorization"))
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}

		vars := mux.Vars(r)
		idStr, ok := vars["id"]
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "missing post ID"})
			return
		}
		postID, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid post ID"})
			return
		}
		err = router.post.DeletePost(r.Context(), client, postID, appId, token)
		if err != nil {
			statusCode := http.StatusInternalServerError
			if errors.Is(err, services.ErrorPermissionDenied) {
				statusCode = http.StatusForbidden
			}
			if errors.Is(err, services.ErrorTokenExpired) {
				statusCode = http.StatusUnauthorized
			}
			w.WriteHeader(statusCode)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}

		if err := json.NewEncoder(w).Encode("success"); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
	}
}

func (router *Router) GetPostByIDHandler(client *grpc.Client, appId int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		token, err := router.getToken(r.Header.Get("Authorization"))
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}

		vars := mux.Vars(r)
		idStr, ok := vars["id"]
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "missing post ID"})
			return
		}
		postID, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid post ID"})
			return
		}

		record, err := router.post.GetByID(r.Context(), client, postID, appId, token)
		if err != nil {
			statusCode := http.StatusInternalServerError
			if errors.Is(err, services.ErrorPermissionDenied) {
				statusCode = http.StatusForbidden
			}
			if errors.Is(err, services.ErrorTokenExpired) {
				statusCode = http.StatusUnauthorized
			}
			w.WriteHeader(statusCode)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}

		if err := json.NewEncoder(w).Encode(record); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
	}
}
