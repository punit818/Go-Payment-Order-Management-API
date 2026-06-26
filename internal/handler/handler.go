package handler

import (
	"errors"
	"net/http"
	"strconv"

	"payment-order-api/internal/auth"
	"payment-order-api/internal/middleware"
	"payment-order-api/internal/model"
	"payment-order-api/internal/repository"
	"payment-order-api/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	auth     *service.AuthService
	products *service.ProductService
	orders   *service.OrderService
	payments *service.PaymentService
	jwt      *auth.Service
}

func New(authSvc *service.AuthService, products *service.ProductService, orders *service.OrderService, payments *service.PaymentService, jwt *auth.Service) *Handler {
	return &Handler{auth: authSvc, products: products, orders: orders, payments: payments, jwt: jwt}
}

func (h *Handler) Register(router *gin.Engine) {
	router.GET("/health", h.health)
	router.GET("/swagger", h.swagger)
	router.StaticFile("/swagger/openapi.yaml", "docs/openapi.yaml")
	router.POST("/register", h.register)
	router.POST("/login", h.login)

	protected := router.Group("/")
	protected.Use(middleware.JWT(h.jwt))
	protected.POST("/products", h.createProduct)
	protected.GET("/products", h.listProducts)
	protected.GET("/products/:id", h.getProduct)
	protected.PUT("/products/:id", h.updateProduct)
	protected.DELETE("/products/:id", h.deleteProduct)
	protected.POST("/orders", h.createOrder)
	protected.GET("/orders/:id", h.getOrder)
	protected.POST("/payments", h.createPayment)
	protected.GET("/payments/:id", h.getPayment)
}

func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) swagger(c *gin.Context) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`<!doctype html>
<html><head><title>Payment Order API</title><link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"></head>
<body><div id="swagger-ui"></div><script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
<script>SwaggerUIBundle({url:"/swagger/openapi.yaml",dom_id:"#swagger-ui"});</script></body></html>`))
}

func (h *Handler) register(c *gin.Context) {
	var req model.RegisterRequest
	if !bind(c, &req) {
		return
	}
	resp, err := h.auth.Register(c.Request.Context(), req)
	respond(c, resp, err, http.StatusCreated)
}

func (h *Handler) login(c *gin.Context) {
	var req model.LoginRequest
	if !bind(c, &req) {
		return
	}
	resp, err := h.auth.Login(c.Request.Context(), req)
	respond(c, resp, err, http.StatusOK)
}

func (h *Handler) createProduct(c *gin.Context) {
	var product model.Product
	if !bind(c, &product) {
		return
	}
	resp, err := h.products.Create(c.Request.Context(), product)
	respond(c, resp, err, http.StatusCreated)
}

func (h *Handler) listProducts(c *gin.Context) {
	resp, err := h.products.List(c.Request.Context())
	respond(c, resp, err, http.StatusOK)
}

func (h *Handler) getProduct(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	resp, err := h.products.Get(c.Request.Context(), id)
	respond(c, resp, err, http.StatusOK)
}

func (h *Handler) updateProduct(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var product model.Product
	if !bind(c, &product) {
		return
	}
	product.ID = id
	resp, err := h.products.Update(c.Request.Context(), product)
	respond(c, resp, err, http.StatusOK)
}

func (h *Handler) deleteProduct(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	err := h.products.Delete(c.Request.Context(), id)
	respond(c, model.MessageResponse{Message: "product deleted"}, err, http.StatusOK)
}

func (h *Handler) createOrder(c *gin.Context) {
	var req model.CreateOrderRequest
	if !bind(c, &req) {
		return
	}
	order, payment, err := h.orders.Create(c.Request.Context(), middleware.UserID(c), req)
	if err != nil {
		respond(c, nil, err, http.StatusOK)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{
		"message":    "Payment is being processed.",
		"order":      order,
		"payment_id": payment.ID,
	})
}

func (h *Handler) getOrder(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	resp, err := h.orders.Get(c.Request.Context(), id)
	respond(c, resp, err, http.StatusOK)
}

func (h *Handler) createPayment(c *gin.Context) {
	var req model.CreatePaymentRequest
	if !bind(c, &req) {
		return
	}
	payment, err := h.payments.Create(c.Request.Context(), req.OrderID)
	if err != nil {
		respond(c, nil, err, http.StatusOK)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "Payment is being processed.", "payment_id": payment.ID})
}

func (h *Handler) getPayment(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	resp, err := h.payments.Get(c.Request.Context(), id)
	respond(c, resp, err, http.StatusOK)
}

func bind(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return false
	}
	return true
}

func idParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid id"})
		return 0, false
	}
	return id, true
}

func respond(c *gin.Context, data any, err error, successCode int) {
	if err == nil {
		c.JSON(successCode, data)
		return
	}
	switch {
	case errors.Is(err, repository.ErrNotFound):
		c.JSON(http.StatusNotFound, model.ErrorResponse{Error: "resource not found"})
	case errors.Is(err, repository.ErrInsufficientStock):
		c.JSON(http.StatusConflict, model.ErrorResponse{Error: "insufficient stock"})
	default:
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
	}
}
