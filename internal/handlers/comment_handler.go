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

type CreateCommentRequest struct {
	PostID  int64  `json:"post_id"`
	Content string `json:"content"`
}

type UpdateCommentRequest struct {
	Content string `json:"content"`
}

func (router *Router) CreateCommentHandler(client *grpc.Client, appId int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		token, err := router.getToken(r.Header.Get("Authorization"))
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}

		var req CreateCommentRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid request body"})
			return
		}

		createCommentResult, err := router.comment.Comment(r.Context(), client, req.PostID, req.Content, appId, token)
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
		if err := json.NewEncoder(w).Encode(CreatedResponse{ID: createCommentResult}); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
	}
}

func (router *Router) GetAllCommentsByPostIDHandler(client *grpc.Client, appId int64) http.HandlerFunc {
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

		comments, err := router.comment.GetAllCommentsByPostID(r.Context(), client, postID, appId, token)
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

		if err := json.NewEncoder(w).Encode(comments); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
	}
}

func (router *Router) UpdateCommentHandler(client *grpc.Client, appId int64) http.HandlerFunc {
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
			json.NewEncoder(w).Encode(ErrorResponse{Error: "missing comment ID"})
			return
		}
		commentID, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid comment ID"})
			return
		}

		var req UpdateCommentRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid request body"})
			return
		}

		err = router.comment.UpdateComment(r.Context(), client, commentID, req.Content, appId, token)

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

func (router *Router) DeleteCommentHandler(client *grpc.Client, appId int64) http.HandlerFunc {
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

		commentID, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid post ID"})
			return
		}

		err = router.comment.DeleteComment(r.Context(), client, commentID, appId, token)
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
		if err := json.NewEncoder(w).Encode("success"); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
	}
}
