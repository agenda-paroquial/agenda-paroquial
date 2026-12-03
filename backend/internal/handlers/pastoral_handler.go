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

type PastoralHandler struct {
	pastoralRepo *repository.PastoralRepository
	auditLogger  *audit.Logger
}

func NewPastoralHandler(pastoralRepo *repository.PastoralRepository, auditLogger *audit.Logger) *PastoralHandler {
	return &PastoralHandler{
		pastoralRepo: pastoralRepo,
		auditLogger:  auditLogger,
	}
}

// ListPastorals returns all pastorals
func (h *PastoralHandler) ListPastorals(c *gin.Context) {
	onlyActive := true
	list, err := h.pastoralRepo.ListPastorals(c.Request.Context(), onlyActive)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	for i := range list {
		list[i].CoordinatorPersonID = nil
		list[i].SubstitutePersonID = nil
	}
	c.JSON(http.StatusOK, list)
}

// GetPastoral returns single pastoral
func (h *PastoralHandler) GetPastoral(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}
	p, err := h.pastoralRepo.GetPastoralByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	if p == nil || p.Status != "active" {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pastoral não encontrada"})
		return
	}
	p.CoordinatorPersonID = nil
	p.SubstitutePersonID = nil
	c.JSON(http.StatusOK, p)
}

// CreatePastoral creates a pastoral (Admin only)
func (h *PastoralHandler) CreatePastoral(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)

	var p models.Pastoral
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}

	ctx := c.Request.Context()
	if err := h.pastoralRepo.CreatePastoral(ctx, &p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar pastoral"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionInsert,
		EntityName: "pastorals",
		EntityID:   p.ID.String(),
		NewValues:  audit.ToJSONRaw(p),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    "Nova pastoral criada: " + p.Name,
	})

	c.JSON(http.StatusCreated, p)
}

// UpdatePastoral updates pastoral
func (h *PastoralHandler) UpdatePastoral(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var p models.Pastoral
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}
	p.ID = id

	ctx := c.Request.Context()
	old, _ := h.pastoralRepo.GetPastoralByID(ctx, id)

	if err := h.pastoralRepo.UpdatePastoral(ctx, &p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar pastoral"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionUpdate,
		EntityName: "pastorals",
		EntityID:   p.ID.String(),
		OldValues:  audit.ToJSONRaw(old),
		NewValues:  audit.ToJSONRaw(p),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    "Pastoral atualizada: " + p.Name,
	})

	c.JSON(http.StatusOK, p)
}

func (h *PastoralHandler) membershipScope(c *gin.Context, pastoralID uuid.UUID) (*uuid.UUID, bool) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	if claims.Role == models.RoleAdmin {
		return nil, true
	}
	if claims.PersonID == nil {
		c.Status(http.StatusForbidden)
		return nil, false
	}
	allowed, err := h.pastoralRepo.HasPastoralAssignment(c.Request.Context(), pastoralID, *claims.PersonID, claims.Role)
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return nil, false
	}
	if !allowed {
		c.Status(http.StatusForbidden)
		return nil, false
	}
	return claims.PersonID, true
}

// AddMember registers person participation in pastoral
func (h *PastoralHandler) AddMember(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	pastoralID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de pastoral inválido"})
		return
	}

	var req struct {
		PersonID uuid.UUID `json:"person_id"`
		Role     string    `json:"role"` // member, coordinator, substitute
		Notes    string    `json:"notes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}

	actor, allowed := h.membershipScope(c, pastoralID)
	if !allowed {
		return
	}
	if req.Role == "" {
		req.Role = "member"
	}

	if actor != nil && req.Role != "member" {
		c.Status(http.StatusForbidden)
		return
	}
	ctx := c.Request.Context()
	if err := h.pastoralRepo.AddMember(ctx, pastoralID, req.PersonID, req.Role, req.Notes, actor, claims.Role); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao vincular membro"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionInsert,
		EntityName: "pastoral_members",
		EntityID:   pastoralID.String(),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    "Membro vinculado à pastoral com papel: " + req.Role,
	})

	c.JSON(http.StatusOK, gin.H{"message": "Participante vinculado com sucesso"})
}

// RemoveMember marks member participation as ended
func (h *PastoralHandler) RemoveMember(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	pastoralID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de pastoral inválido"})
		return
	}
	personID, err := uuid.Parse(c.Param("person_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de pessoa inválido"})
		return
	}

	actor, allowed := h.membershipScope(c, pastoralID)
	if !allowed {
		return
	}
	ctx := c.Request.Context()
	if err := h.pastoralRepo.RemoveMember(ctx, pastoralID, personID, actor, claims.Role); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao registrar saída de participante"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionUpdate,
		EntityName: "pastoral_members",
		EntityID:   pastoralID.String(),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    "Saída de participante registrada na pastoral.",
	})

	c.JSON(http.StatusOK, gin.H{"message": "Saída registrada com sucesso"})
}

// ListMembers returns all participants for a pastoral
func (h *PastoralHandler) ListMembers(c *gin.Context) {
	pastoralID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de pastoral inválido"})
		return
	}
	actor, allowed := h.membershipScope(c, pastoralID)
	if !allowed {
		return
	}
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	members, err := h.pastoralRepo.ListMembers(c.Request.Context(), pastoralID, actor, claims.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, members)
}

// GetReports returns report summaries required by Section 5
func (h *PastoralHandler) GetReports(c *gin.Context) {
	report, err := h.pastoralRepo.GetReportSummary(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, report)
}
