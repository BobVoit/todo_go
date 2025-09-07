package controllers

import (
	"database/sql"
	"net/http"
	"todoapi/internal/models"
	"todoapi/internal/response"

	"todoapi/internal/storage"

	"github.com/gin-gonic/gin"
)

func CreateTask(c *gin.Context) {
	var task models.Task
	if err := c.ShouldBindJSON(&task); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	query := `INSERT INTO tasks (title, description, completed) VALUES (?, ?, ?)`
	res, err := storage.DB.Exec(query, task.Title, task.Description, task.Completed)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	id, err := res.LastInsertId()
	if err == nil {
		task.ID = uint(id)
	}

	response.Succes(c, task)
}

func GetTasks(c *gin.Context) {
	rows, err := storage.DB.Query("SELECT id, title, description, completed, created_at, updated_at FROM tasks")
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	tasks := []models.Task{}
	for rows.Next() {
		var task models.Task
		var completedInt int
		err := rows.Scan(&task.ID, &task.Title, &task.Description, &completedInt, &task.CreatedAt, &task.UpdatedAt)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, err.Error())
			return
		}
		task.Completed = completedInt == 1
		tasks = append(tasks, task)
	}
	response.Succes(c, tasks)
}

func GetTaskByID(c *gin.Context) {
	id := c.Param("id")

	var task models.Task
	var completedInt int
	row := storage.DB.QueryRow("SELECT id, title, description, completed, created_at, updated_at FROM tasks WHERE id = ?", id)
	err := row.Scan(&task.ID, &task.Title, &task.Description, &completedInt, &task.CreatedAt, &task.UpdatedAt)
	if err == sql.ErrNoRows {
		response.Error(c, http.StatusNotFound, "Task not found")
		return
	} else if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	task.Completed = completedInt == 1

	response.Succes(c, task)
}

func UpdateTask(c *gin.Context) {
	id := c.Param("id")
	var input models.Task
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	query := `
        UPDATE tasks SET title = ?, description = ?, completed = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?
    `
	res, err := storage.DB.Exec(query, input.Title, input.Description, input.Completed, id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	if rowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "Task not found")
		return
	}

	response.Succes(c, input)
}

func DeleteTask(c *gin.Context) {
	id := c.Param("id")
	res, err := storage.DB.Exec("DELETE FROM tasks WHERE id = ?", id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	if rowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "Task not found")
		return
	}

	response.Succes(c, nil)
}
