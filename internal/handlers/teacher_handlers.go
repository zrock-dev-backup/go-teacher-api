package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mock/go-oneroster-mock/internal/models"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// BasicTeacherResponse A response
type BasicTeacherResponse struct {
	ID        int    `json:"teacher_id"`
	Title     string `json:"teacher_title"`
	FirstName string `json:"teacher_first_name"`
	LastName  string `json:"teacher_last_name"`
	Timezone  string `json:"teacher_timezone"`
}

// CreateTeacher godoc
// @Summary Create a new teacher
// @Description Adds a new teacher to the system.
// @Tags Teacher
// @Accept json
// @Produce json
// @Param teacher body models.Teacher true "Teacher details"
// @Security BearerAuth
// @Success 201 {object} models.Teacher
// @Router /api/v1/teacher [post]
func (h *Handler) CreateTeacher(c *gin.Context) {
	span := trace.SpanFromContext(c.Request.Context())
	addAuditAttributes(c, span)

	var req models.Teacher
	if err := c.ShouldBindJSON(&req); err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.Bool("audit.success", false))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// Ensure the new record is not marked as deleted
	req.IsDeleted = false

	// TODO: Call your repository method to add the teacher to the snapshot safely
	// e.g., h.Repo.AddTeacher(req)
	err := h.Repo.CreateTeacher(req)
	if err != nil {
		span.SetAttributes(attribute.Bool("audit.success", false))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create teacher"})
		return
	}

	span.SetAttributes(attribute.Int("audit.resource.teacher_id", req.ID))
	span.SetAttributes(attribute.Bool("audit.success", true))
	c.JSON(http.StatusCreated, req)
}

// UpdateTeacher godoc
// @Summary Update an existing teacher
// @Description Updates teacher details by ID.
// @Tags Teacher
// @Accept json
// @Produce json
// @Param id path string true "Teacher ID"
// @Param teacher body models.Teacher true "Updated teacher details"
// @Security BearerAuth
// @Success 200 {object} models.Teacher
// @Router /api/v1/teacher/{id} [put]
func (h *Handler) UpdateTeacher(c *gin.Context) {
	span := trace.SpanFromContext(c.Request.Context())
	addAuditAttributes(c, span)

	id := c.Param("id")
	span.SetAttributes(attribute.String("audit.resource.teacher_id", id))

	i, err := strconv.Atoi(id)
	if err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.Bool("audit.success", false))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	snapshot := h.Repo.GetSnapshot()
	existing, exists := snapshot.TeacherMap[i]
	if !exists || existing.IsDeleted {
		span.RecordError(nil, trace.WithAttributes(attribute.String("error.msg", "teacher not found")))
		span.SetAttributes(attribute.Bool("audit.success", false))
		c.JSON(http.StatusNotFound, gin.H{"error": "Teacher not found"})
		return
	}

	var req models.Teacher
	if err := c.ShouldBindJSON(&req); err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.Bool("audit.success", false))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// Protect the ID and IsDeleted flag from being overwritten
	req.ID = i
	req.IsDeleted = existing.IsDeleted

	err = h.Repo.UpdateTeacher(req)
	if err != nil {
		span.SetAttributes(attribute.Bool("audit.success", false))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create teacher"})
		return
	}

	span.SetAttributes(attribute.Bool("audit.success", true))
	c.JSON(http.StatusOK, req)
}

// DeleteTeacher godoc
// @Summary Soft delete teacher by ID
// @Description Marks a teacher as deleted.
// @Tags Teacher
// @Param id path string true "Teacher ID"
// @Security BearerAuth
// @Produce json
// @Success 204 "No Content"
// @Router /api/v1/teacher/{id} [delete]
func (h *Handler) DeleteTeacher(c *gin.Context) {
	span := trace.SpanFromContext(c.Request.Context())
	addAuditAttributes(c, span)

	id := c.Param("id")
	span.SetAttributes(attribute.String("audit.resource.teacher_id", id))
	i, err := strconv.Atoi(id)
	if err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.Bool("audit.success", false))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	snapshot := h.Repo.GetSnapshot()
	existing, exists := snapshot.TeacherMap[i]
	if !exists || existing.IsDeleted {
		span.RecordError(nil, trace.WithAttributes(attribute.String("error.msg", "teacher not found")))
		span.SetAttributes(attribute.Bool("audit.success", false))
		c.JSON(http.StatusNotFound, gin.H{"error": "Teacher not found"})
		return
	}

	// This method should simply set IsDeleted to true for this teacher ID.
	// e.g., h.Repo.SoftDeleteTeacher(id)
	err = h.Repo.DeleteTeacher(i)
	if err != nil {
		span.SetAttributes(attribute.Bool("audit.success", false))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create teacher"})
		return
	}

	span.SetAttributes(attribute.Bool("audit.success", true))
	c.Status(http.StatusNoContent)
}

// GetAllTeacher godoc
// @Summary Get all teachers
// @Description Fetches basic teacher details.
// @Tags Teacher
// @Security BearerAuth
// @Produce json
// @Success 200 {array} BasicTeacherResponse
// @Router /api/v1/teacher [get]
func (h *Handler) GetAllTeacher(c *gin.Context) {
	span := trace.SpanFromContext(c.Request.Context())
	addAuditAttributes(c, span)
	snapshot := h.Repo.GetSnapshot()

	var response []BasicTeacherResponse
	for _, item := range snapshot.Teachers {
		// Filter out soft-deleted records
		if item.IsDeleted {
			continue
		}
		response = append(response, BasicTeacherResponse{
			ID:        item.ID,
			Title:     item.Title,
			FirstName: item.FirstName,
			LastName:  item.LastName,
			Timezone:  item.Timezone,
		})
	}

	span.SetAttributes(attribute.Bool("audit.success", true))
	// Return empty array instead of null when there are no records
	if response == nil {
		response = []BasicTeacherResponse{}
	}

	c.JSON(http.StatusOK, response)
}

// GetTeacher godoc
// @Summary Get teacher by ID
// @Description Fetch teacher details by ID.
// @Tags Teacher
// @Param id path string true "Teacher ID"
// @Security BearerAuth
// @Produce json
// @Success 200 {object} models.Teacher
// @Router /api/v1/teacher/{id} [get]
func (h *Handler) GetTeacher(c *gin.Context) {
	span := trace.SpanFromContext(c.Request.Context())
	addAuditAttributes(c, span)
	id := c.Param("id")
	span.SetAttributes(attribute.String("audit.resource.teacher_id", id))
	snapshot := h.Repo.GetSnapshot()

	i, err := strconv.Atoi(id)
	if err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.Bool("audit.success", false))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	teacherResp, exists := snapshot.TeacherMap[i]
	// Also check if the record is soft-deleted
	if !exists || teacherResp.IsDeleted {
		span.RecordError(nil, trace.WithAttributes(attribute.String("error.msg", "teacher not found")))
		span.SetAttributes(attribute.Bool("audit.success", false))
		c.JSON(http.StatusNotFound, gin.H{"error": "Teacher not found"})
		return
	}

	c.JSON(http.StatusOK, teacherResp)
}
