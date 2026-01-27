package hybridsystem

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Get employee handler
func (a *HybridHandler) GetEmployeeHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	// LOG read action
	go LogActivity("GET_EMPLOYEE", "system")

	value, err := a.Redis.Client.Get(a.Ctx, id).Result()
	if err == nil {
		log.Println("cache Hit..")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(value))
		return
	}

	log.Println("cache miss , querying MySQL...")
	row := a.MySQl.DB.QueryRow("SELECT id , name , email FROM employees WHERE id= ?", id)

	var employee Employee
	if err := row.Scan(&employee.ID, &employee.Name, &employee.Email); err != nil {
		http.Error(w, "employee not found", http.StatusNotFound)
		return
	}
	jsonData, err := json.Marshal(employee)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	go a.Redis.Client.Set(a.Ctx, id, jsonData, 10*time.Second)

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}

// Get student handler
func (a *HybridHandler) GetStudentHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	// LOG read action
	go LogActivity("GET_STUDENT", "system")

	value, err := a.Redis.Client.Get(a.Ctx, id).Result()
	if err == nil {
		log.Println("cache Hit..")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(value))
		return
	}
	log.Println("cache miss , Querying MongoDB...")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}
	var students Student
	ctx, cancel := context.WithTimeout(a.Ctx, 5*time.Second)
	defer cancel()

	err = a.MongoDB.Student.FindOne(ctx, bson.M{"_id": objID}).Decode(&students)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonData, err := json.Marshal(students)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	go a.Redis.Client.Set(a.Ctx, id, jsonData, 10*time.Minute)

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)

}
