package handlers

import (
	"database/sql"
	"net/http"
	"p2-gc01-komacato/config"
	"p2-gc01-komacato/models"

	"github.com/labstack/echo/v4"
)

// function create employee handler
func CreateEmployee(c echo.Context) error {
	// create new employee struct
	var employee models.Employee

	// bind request body to employee struct
	if err := c.Bind(&employee); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// validate required fields
	if employee.Name == "" || employee.Email == "" || employee.Phone == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name, email, and phone are required"})
	}

	// insert employee data into database
	query := `INSERT INTO employees (name, email, phone) VALUES (?, ?, ?)`

	// execute query
	result, err := config.DB.Exec(
		query,
		employee.Name,
		employee.Email,
		employee.Phone,
	)

	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// get last inserted ID
	id, err := result.LastInsertId()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve last insert ID"})
	}

	// set id to employee struct
	employee.ID = int(id)

	// respone success with employee data
	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message":  "Employee created successfully",
		"employee": employee,
	})
}

// function get all employee
func GetAllEmployees(c echo.Context) error {

	// query select employee
	rows, err := config.DB.Query("SELECT id, name, email FROM employees")

	// if query error
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	// close rows after function return
	defer rows.Close()

	// create slice to store employee data
	var employees []map[string]interface{}

	// loop through rows
	for rows.Next() {
		var id int
		var name string
		var email string

		// scan data from database
		if err := rows.Scan(&id, &name, &email); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}

		// append employee data to slice
		employees = append(employees, map[string]interface{}{
			"id":    id,
			"name":  name,
			"email": email,
		})
	}

	// response success with employee data
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":   "Employees retrieved successfully",
		"employees": employees,
	})
}

// function get employee by id
func GetEmployeeByID(c echo.Context) error {
	// get id from path parameter
	id := c.Param("id")

	// variable employee
	var employee models.Employee

	// query select employee by id
	query := `SELECT id, name, email, phone, created_at, updated_at FROM employees WHERE id = ?`

	// execute query
	err := config.DB.QueryRow(query, id).Scan(
		&employee.ID,
		&employee.Name,
		&employee.Email,
		&employee.Phone,
		&employee.CreatedAt,
		&employee.UpdatedAt,
	)

	// if query error
	if err != nil {
		if err == sql.ErrNoRows {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Employee not found"})
		}
		// if query error
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// response success with employee data
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":  "Employee retrieved successfully",
		"employee": employee,
	})

}

// function update employee
func UpdateEmployee(c echo.Context) error {
	// get id from path parameter
	id := c.Param("id")

	// variable employee
	var employee models.Employee

	// bind request body to employee struct
	if err := c.Bind(&employee); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// query update employee
	query := `UPDATE employees SET name = ?, email = ?, phone = ?, updated_at = NOW() WHERE id = ?`

	// execute query
	result, err := config.DB.Exec(
		query,
		employee.Name,
		employee.Email,
		employee.Phone,
		id,
	)

	// if query error
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// check rows affected
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// if employee not found
	if rowsAffected == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Employee not found"})
	}

	// response success
	return c.JSON(http.StatusOK, map[string]string{"message": "Employee updated successfully"})
}

// function delete employee
func DeleteEmployee(c echo.Context) error {
	// get id from path parameter
	id := c.Param("id")

	// query delete employee
	query := `DELETE FROM employees WHERE id = ?`

	// execute query
	result, err := config.DB.Exec(query, id)

	// if query error
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// check rows affected
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	// if employee not found
	if rowsAffected == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Employee not found"})
	}

	// response success
	return c.JSON(http.StatusOK, map[string]string{"message": "Employee deleted successfully"})
}
