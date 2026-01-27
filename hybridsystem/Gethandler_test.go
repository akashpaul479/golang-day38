package hybridsystem_test

import (
	"context"
	"encoding/json"
	"hybridsystem/hybridsystem"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestHybridHandler_GetEmployeeHandler(t *testing.T) {
	tests := []struct {
		name     string // description of this test case
		id       int
		willpass bool
	}{
		{
			name:     "valid id",
			id:       1,
			willpass: true,
		},
		{
			name:     "invalid id",
			id:       1093,
			willpass: false,
		},
	}
	os.Setenv("REDIS_ADDR", "localhost:6379")
	os.Setenv("MYSQL_DSN", "root:root@tcp(127.0.0.1:3306)/Hybrid_System")

	redisInstance, err := hybridsystem.ConnectRedis()
	if err != nil {
		panic(err)
	}
	mySqlInstance, err := hybridsystem.ConnectMySQL()
	if err != nil {
		panic(err)
	}
	handler := &hybridsystem.HybridHandler{Redis: redisInstance, MySQl: mySqlInstance, Ctx: context.Background()}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler.MySQl.DB.Exec("DELETE FROM employees")
			handler.Redis.Client.FlushAll(handler.Ctx)

			employeeID := tt.id
			if tt.willpass {
				res, err := handler.MySQl.DB.Exec("INSERT INTO employees (name , email) VALUES (? , ?)", "Akash", "akashpaul@gmail.com")
				if err != nil {
					t.Fatal(err)
				}
				id, _ := res.LastInsertId()
				employeeID = int(id)
			}

			r := httptest.NewRequest(http.MethodGet, "/employees/"+strconv.Itoa(employeeID), nil)
			r = mux.SetURLVars(r, map[string]string{"id": strconv.Itoa(employeeID)})
			w := httptest.NewRecorder()
			handler.GetEmployeeHandler(w, r)

			if tt.willpass {
				if w.Code != http.StatusOK {
					t.Fatalf("Expected ok status , got %d", w.Code)
				}
				var employee hybridsystem.Employee
				if err := json.NewDecoder(w.Body).Decode(&employee); err != nil {
					t.Fatalf("Failed to decode response : %v", err)
				}
				if employee.ID != employeeID {
					t.Fatalf("Expected id %d , got %d", employeeID, employee.ID)
				}
			} else {
				if w.Code != http.StatusNotFound {
					t.Fatalf("Expected not ok status , got %d", w.Code)
				}
			}
		})
	}
}

func TestHybridHandler_GetStudentHandler(t *testing.T) {
	tests := []struct {
		name     string // description of this test case
		id       string
		willpass bool
	}{
		{
			name:     "valid id",
			id:       primitive.NewObjectID().Hex(),
			willpass: true,
		},
		{
			name:     "invalid id",
			id:       "7359",
			willpass: false,
		},
	}
	os.Setenv("REDIS_ADDR", "localhost:6379")
	os.Setenv("MONGO_URI", "mongodb://localhost:27017")
	os.Setenv("MONGO_DB", "Hybrid_System")

	redisInstance, err := hybridsystem.ConnectRedis()
	if err != nil {
		panic(err)
	}
	mongoDBInstance, err := hybridsystem.ConnectMongoDB()
	if err != nil {
		panic(err)
	}
	handler := &hybridsystem.HybridHandler{Redis: redisInstance, MongoDB: mongoDBInstance, Ctx: context.Background()}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			if tt.willpass {
				objID, _ := primitive.ObjectIDFromHex(tt.id)
				teststudent := hybridsystem.Student{
					ID:    objID,
					Name:  "Akash",
					Email: "akashpaul@gmail.com",
				}
				_, err := handler.MongoDB.Student.InsertOne(handler.Ctx, teststudent)
				if err != nil {
					t.Fatal(err)
				}
			}

			r := httptest.NewRequest(http.MethodGet, "/students/"+tt.id, nil)
			r = mux.SetURLVars(r, map[string]string{"id": tt.id})
			w := httptest.NewRecorder()

			handler.GetStudentHandler(w, r)

			if tt.willpass {
				if w.Code != http.StatusOK {
					t.Fatalf("Expected ok status , got %d", w.Code)
				}
				var student hybridsystem.Student
				if err := json.NewDecoder(w.Body).Decode(&student); err != nil {
					t.Fatalf("failed to decode response : %v", err)
				}
				if student.ID.Hex() != tt.id {
					t.Fatalf("Expected id %s , got %s", student.ID.Hex(), tt.id)
				}
			} else {
				if w.Code != http.StatusBadRequest {
					t.Fatalf("Expected not ok status , got %d", w.Code)
				}
			}
		})
	}
}
