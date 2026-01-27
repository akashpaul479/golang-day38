package hybridsystem_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hybridsystem/hybridsystem"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestHybridHandler_UpdateEmployeeHandler(t *testing.T) {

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

	_, err = handler.MySQl.DB.Exec("INSERT INTO employees (id , name , email) VALUES (1 , 'Akash','akash@gmail.com') ON DUPLICATE KEY UPDATE name='Akash' , email='akash@gmail.com'")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string // description of this test case
		id       string
		employee hybridsystem.Employee
		willpass bool
	}{
		{
			name: "valid update",
			employee: hybridsystem.Employee{
				ID:    1,
				Name:  "Akash paul",
				Email: "akashpaul@gmail.com",
			},
			willpass: true,
		},
		{
			name: "invalid name",
			employee: hybridsystem.Employee{
				ID:    1,
				Name:  "",
				Email: "akashpaul@gmail.com",
			},
			willpass: false,
		},
		{
			name: "invalid id format",
			id:   "7754",
			employee: hybridsystem.Employee{

				Name:  "Akash",
				Email: "akashpaul@gmail.com",
			},
			willpass: false,
		},
		{
			name: "invalid email",
			employee: hybridsystem.Employee{
				ID:    1,
				Name:  "Akash",
				Email: "",
			},
			willpass: false,
		},
		{
			name: "email without prefix",
			employee: hybridsystem.Employee{
				ID:    1,
				Name:  "Akash",
				Email: "@gmail.com",
			},
			willpass: false,
		},
		{
			name: "withspace name",
			employee: hybridsystem.Employee{
				ID:    1,
				Name:  "   ",
				Email: "akashpaul@gmail.com",
			},
			willpass: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userBytee, err := json.Marshal(tt.employee)
			if err != nil {
				t.Fatalf("Failed to marshal : %v", err)
			}
			buffer := bytes.NewBuffer(userBytee)
			r := httptest.NewRequest(http.MethodPut, "/employees/"+fmt.Sprint(tt.employee.ID), buffer)
			r = mux.SetURLVars(r, map[string]string{"id": fmt.Sprint(tt.employee.ID)})
			w := httptest.NewRecorder()

			handler.UpdateEmployeeHandler(w, r)

			if tt.willpass {
				if w.Code != http.StatusOK {
					t.Fatalf("Expected ok status , got %d", w.Code)
				}
				var updated hybridsystem.Employee
				if err := json.NewDecoder(w.Body).Decode(&updated); err != nil {
					t.Fatalf("failed to decode response : %v", err)
				}
				if updated.Name != tt.employee.Name {
					t.Fatalf("Expected name %s , got %s", tt.employee.Name, updated.Name)
				}
				if updated.Email != tt.employee.Email {
					t.Fatalf("Expected email %s , got %s", tt.employee.Email, updated.Email)
				}

			} else {
				if w.Code == http.StatusOK {
					t.Fatalf("Expected not ok status , got %d", w.Code)
				}
			}
		})
	}
}

func TestHybridHandler_UpdateStudentHandler(t *testing.T) {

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

	res, err := handler.MongoDB.Student.InsertOne(context.Background(), hybridsystem.Student{Name: "Akash", Email: "akash@gmail.com"})
	if err != nil {
		t.Fatal(err)
	}
	id := res.InsertedID.(primitive.ObjectID)
	validID := id.Hex()

	tests := []struct {
		name     string // description of this test case
		id       string
		student  hybridsystem.Student
		willpass bool
	}{
		{
			name: "valid update",
			id:   validID,
			student: hybridsystem.Student{
				ID:    id,
				Name:  "Akash paul",
				Email: "akashpaul@gmail.com",
			},
			willpass: true,
		},
		{
			name: "invalid id format",
			id:   "5367",
			student: hybridsystem.Student{
				Name:  "Akash",
				Email: "akash@gmail.com",
			},
			willpass: false,
		},
		{
			name: "invalid name",
			id:   validID,
			student: hybridsystem.Student{
				ID:    id,
				Name:  "",
				Email: "akashpaul@gmail.com",
			},
			willpass: false,
		},
		{
			name: "invalid email",
			id:   validID,
			student: hybridsystem.Student{
				ID:    id,
				Name:  "Akash",
				Email: "",
			},
			willpass: false,
		},
		{
			name: "email without prefix",
			id:   validID,
			student: hybridsystem.Student{
				ID:    id,
				Name:  "Akash",
				Email: "@gmail.com",
			},
			willpass: false,
		},
		{
			name: "withspace name",
			id:   validID,
			student: hybridsystem.Student{
				Name:  "   ",
				Email: "akash@gmail.com",
			},
			willpass: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userByte, err := json.Marshal(tt.student)
			if err != nil {
				t.Fatal("failed to marshal", err)
			}
			buffer := bytes.NewBuffer(userByte)
			r := httptest.NewRequest(http.MethodPut, "/students/"+fmt.Sprint(tt.id), buffer)
			r = mux.SetURLVars(r, map[string]string{"id": fmt.Sprint(tt.id)})
			w := httptest.NewRecorder()

			handler.UpdateStudentHandler(w, r)

			if tt.willpass {
				if w.Code != http.StatusOK {
					t.Fatalf("Expected ok status , got %d", w.Code)
				}
				var updated hybridsystem.Student
				if err := json.NewDecoder(w.Body).Decode(&updated); err != nil {
					t.Fatalf("Failed to decode response : %v", err)
				}
				if updated.Name != tt.student.Name {
					t.Fatalf("Expected name %s , got %s", tt.student.Name, updated.Name)
				}
				if updated.Email != tt.student.Email {
					t.Fatalf("Expected email %s , got %s", tt.student.Email, updated.Email)
				}
				if updated.ID.IsZero() {
					t.Fatal("Expected non zero ID")
				}

			} else {
				if w.Code == http.StatusOK {
					t.Fatalf("Expected not ok status , got %d", w.Code)
				}
			}
		})
	}
}
