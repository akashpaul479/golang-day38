package hybridsystem

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// validate employee
func ValidateEmplloyee(employee Employee) error {
	if strings.TrimSpace(employee.Name) == "" {
		return fmt.Errorf("Empty name or invalid name")
	}
	if strings.TrimSpace(employee.Email) == "" {
		return fmt.Errorf("Empty email or invalid email")
	}
	if !strings.HasSuffix(employee.Email, "@gmail.com") {
		return fmt.Errorf("Email is invalid and do not contain @gmail.com")
	}
	prefix := strings.TrimPrefix(employee.Email, "@gmail.com")
	if prefix == "" {
		return fmt.Errorf("Email must contains a prefix before @gmail.com ")
	}
	return nil
}

// validate employee
func ValidateStudent(student Student) error {
	if strings.TrimSpace(student.Name) == "" {
		return fmt.Errorf("Empty name or invalid name")
	}
	if strings.TrimSpace(student.Email) == "" {
		return fmt.Errorf("Empty email or invalid email")
	}
	if !strings.HasSuffix(student.Email, "@gmail.com") {
		return fmt.Errorf("Email is invalid and do not contain @gmail.com")
	}
	prefix := strings.TrimPrefix(student.Email, "@gmail.com")
	if prefix == "" {
		return fmt.Errorf("Email must contains a prefix before @gmail.com ")
	}
	return nil
}

// createhandler with databases(redis and MySQL)
func (a *HybridHandler) CreateEmployeeHandler(w http.ResponseWriter, r *http.Request) {
	var employee Employee
	if err := json.NewDecoder(r.Body).Decode(&employee); err != nil {
		http.Error(w, "Failed to decode response", http.StatusInternalServerError)
		return
	}
	if err := ValidateEmplloyee(employee); err != nil {
		w.Header().Set("Comtent_Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"err": err.Error()})
		return
	}
	res, err := a.MySQl.DB.Exec("INSERT INTO employees (name , email) VALUES (? , ?)", employee.Name, employee.Email)
	if err != nil {
		http.Error(w, "unable to insert", http.StatusInternalServerError)
		return
	}
	id, err := res.LastInsertId()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	employee.ID = int(id)

	go LogActivity("CREATE_EMPLOYEE", "system")
	go AuditLog("CREATE", "EMPLOYEE", employee.ID, "system")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(employee)
}

// Create handler with databases(redis and mongodb)
func (a *HybridHandler) CreateStudentHandler(w http.ResponseWriter, r *http.Request) {
	var student Student
	if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
		http.Error(w, "failed to decode response", http.StatusInternalServerError)
		return
	}
	if err := ValidateStudent(student); err != nil {
		w.Header().Set("Content_Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"err": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(a.Ctx, 5*time.Second)
	defer cancel()

	res, err := a.MongoDB.Student.InsertOne(ctx, student)
	if err != nil {
		http.Error(w, "unable to connect mongoDB", http.StatusInternalServerError)
		return
	}
	student.ID = res.InsertedID.(primitive.ObjectID)

	jsonData, _ := json.Marshal(student)
	go a.Redis.Client.Set(a.Ctx, student.ID.Hex(), jsonData, 10*time.Second)

	go LogActivity("CREATE_STUDENT", "system")
	go AuditLog("CREATE", "STUDENT", student.ID.Hex(), "system")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(student)
}
