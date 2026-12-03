package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/audit"
	"github.com/paroquia/agenda-paroquial/internal/auth"
	"github.com/paroquia/agenda-paroquial/internal/middleware"
	"github.com/paroquia/agenda-paroquial/internal/models"
	"github.com/paroquia/agenda-paroquial/internal/repository"
)

type PeopleHandler struct {
	peopleRepo  *repository.PeopleRepository
	auditLogger *audit.Logger
}

func NewPeopleHandler(peopleRepo *repository.PeopleRepository, auditLogger *audit.Logger) *PeopleHandler {
	return &PeopleHandler{
		peopleRepo:  peopleRepo,
		auditLogger: auditLogger,
	}
}

// SearchPeople allows finding people by name to prevent duplicated registrations
func (h *PeopleHandler) SearchPeople(c *gin.Context) {
	nameQuery := c.Query("q")
	people, err := h.peopleRepo.SearchPeople(c.Request.Context(), nameQuery, 30)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, people)
}

// GetPerson returns single person
func (h *PeopleHandler) GetPerson(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}
	person, err := h.peopleRepo.GetPersonByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	if person == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pessoa não encontrada"})
		return
	}
	c.JSON(http.StatusOK, person)
}

// CreatePerson creates a person record (Single photo max, LGPD compliant)
func (h *PeopleHandler) CreatePerson(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)

	var p models.Person
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}

	if p.FullName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nome completo é obrigatório"})
		return
	}

	ctx := c.Request.Context()
	if err := h.peopleRepo.CreatePerson(ctx, &p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao cadastrar pessoa"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionInsert,
		EntityName: "people",
		EntityID:   p.ID.String(),
		NewValues:  audit.ToJSONRaw(p),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    "Pessoa cadastrada no Cadastro Único: " + p.FullName,
	})

	c.JSON(http.StatusCreated, p)
}

// UpdatePerson updates person record
func (h *PeopleHandler) UpdatePerson(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var p models.Person
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}
	p.ID = id

	ctx := c.Request.Context()
	old, _ := h.peopleRepo.GetPersonByID(ctx, id)

	if err := h.peopleRepo.UpdatePerson(ctx, &p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar dados"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionUpdate,
		EntityName: "people",
		EntityID:   p.ID.String(),
		OldValues:  audit.ToJSONRaw(old),
		NewValues:  audit.ToJSONRaw(p),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    "Dados de pessoa atualizados: " + p.FullName,
	})

	c.JSON(http.StatusOK, p)
}

// GetPastoralHistory returns participation history across pastorals
func (h *PeopleHandler) GetPastoralHistory(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}
	history, err := h.peopleRepo.ListPersonPastoralHistory(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, history)
}
