package handler

import (
	"github.com/berduk-dev/TODO/internal/model"
	"github.com/berduk-dev/TODO/internal/service"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"strconv"
)

type Handler struct {
	service service.Service
}

func New(service service.Service) Handler {
	return Handler{
		service: service,
	}
}

func (h *Handler) GetUserByID(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.Println("error GetUserByID strconv.Atoi:", err)
		c.JSON(http.StatusBadRequest, "Невалидный запрос")
		return
	}

	user, err := h.service.GetUserByID(c, userID)
	if err != nil {
		log.Println("error h.service.GetUserByID:", err)
		c.JSON(http.StatusInternalServerError, "Произошла ошибка! Попробуйте позже!")
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *Handler) GetPageByID(c *gin.Context) {
	pageID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.Println("error GePageByID strconv.Atoi:", err)
		c.JSON(http.StatusBadRequest, "Невалидный запрос")
		return
	}

	page, err := h.service.GetPageByID(c, pageID)
	if err != nil {
		log.Println("error h.service.GetPageByID:", err)
		c.JSON(http.StatusInternalServerError, "Произошла ошибка! Попробуйте позже!")
		return
	}

	c.JSON(http.StatusOK, page)
}

func (h *Handler) GetPagesByUserID(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.Println("error GetPagesByUserID strconv.Atoi:", err)
		c.JSON(http.StatusBadRequest, "Невалидный запрос")
		return
	}

	pages, err := h.service.GetPagesByUserID(c, userID)
	if err != nil {
		log.Println("error h.service.GetPagesByUserID:", err)
		c.JSON(http.StatusInternalServerError, "Произошла ошибка! Попробуйте позже!")
		return
	}

	c.JSON(http.StatusOK, pages)
}

func (h *Handler) GetTasksByPageID(c *gin.Context) {
	pageID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.Println("error GetTasksByPageID strconv.Atoi:", err)
		c.JSON(http.StatusBadRequest, "Невалидный запрос")
		return
	}

	tasks, err := h.service.GetPagesByUserID(c, pageID)
	if err != nil {
		log.Println("error h.service.GetTasksByPageID:", err)
		c.JSON(http.StatusInternalServerError, "Произошла ошибка! Попробуйте позже!")
		return
	}

	c.JSON(http.StatusOK, tasks)
}

func (h *Handler) CreateUser(c *gin.Context) {
	var req model.CreateUserRequest
	err := c.ShouldBindJSON(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, "У вас невалидный запрос")
		log.Println("error CreateUser ShouldBindJSON:", err)
		return
	}

	err = h.service.CreateUser(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "Произошла ошибка! Попробуйте позже")
		log.Println("error service.CreateUser:", err)
		return
	}

	c.Status(http.StatusOK)
}

func (h *Handler) CreatePage(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.Println("error CreatePage strconv.Atoi:", err)
		c.JSON(http.StatusBadRequest, "Невалидный запрос")
		return
	}

	var req model.CreatePageRequest
	err = c.ShouldBindJSON(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, "У вас невалидный запрос")
		log.Println("error CreatePage ShouldBindJSON:", err)
		return
	}

	err = h.service.CreatePage(c, userID, req)
	if err != nil {
		log.Println("error service.CreatePage:", err)
		c.JSON(http.StatusInternalServerError, "Произошла ошибка! Попробуйте позже")
		return
	}

	c.Status(http.StatusOK)
}

func (h *Handler) CreateTask(c *gin.Context) {
	pageID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.Println("error CreateTask strconv.Atoi:", err)
		c.JSON(http.StatusBadRequest, "Невалидный запрос")
		return
	}

	var req model.CreateTaskRequest
	err = c.ShouldBindJSON(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, "У вас невалидный запрос")
		log.Println("error CreateTask ShouldBindJSON:", err)
		return
	}

	err = h.service.CreateTask(c, pageID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "Произошла ошибка! Попробуйте позже")
		log.Println("error service.CreatePost:", err)
		return
	}

	c.Status(http.StatusOK)
}
