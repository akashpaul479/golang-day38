package hybridsystem

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Update employee handler
func (a *HybridHandler) UpdateEmployeeHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	var employees Employee
	if err := json.NewDecoder(r.Body).Decode(&employees); err != nil {
		http.Error(w, "failed to decode response", http.StatusInternalServerError)
		return
	}
	if err := ValidateEmplloyee(employees); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"err": err.Error()})
		return
	}
	res, err := a.MySQl.DB.Exec("UPDATE employees SET name=? , email=? WHERE id=?", employees.Name, employees.Email, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	rows, err := res.RowsAffected()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if rows == 0 {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	jsonData, err := json.Marshal(employees)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	go a.Redis.Client.Set(a.Ctx, fmt.Sprint(employees.ID), jsonData, 10*time.Second)

	go LogActivity("UPDATE_EMPLOYEE", "system")
	go AuditLog("UPDATE", "EMPLOYEE", employees.ID, "system")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

// update student handler
func (a *HybridHandler) UpdateStudentHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	var students Student
	if err := json.NewDecoder(r.Body).Decode(&students); err != nil {
		http.Error(w, "failed to decode response", http.StatusInternalServerError)
		return
	}
	if err := ValidateStudent(students); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"err": err.Error()})
		return
	}
	objID, _ := primitive.ObjectIDFromHex(id)
	ctx, cancel := context.WithTimeout(a.Ctx, 10*time.Second)
	defer cancel()
	update := bson.M{
		"$set": bson.M{
			"name":  students.Name,
			"email": students.Email,
		},
	}
	res, err := a.MongoDB.Student.UpdateOne(ctx, bson.M{"_id": objID}, update)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if res.MatchedCount == 0 {
		http.Error(w, "User not found", http.StatusNotFound)
	}
	students.ID = objID
	jsonData, err := json.Marshal(students)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	go a.Redis.Client.Set(a.Ctx, id, jsonData, 10*time.Second)

	go LogActivity("UPDATE_STUDENT", "system")
	go AuditLog("UPDATE", "STUDENT", students.ID.Hex(), "system")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(students)
}
