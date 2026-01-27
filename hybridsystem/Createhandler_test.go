package hybridsystem_test

import (
	"bytes"
	"context"
	"encoding/json"
	"hybridsystem/hybridsystem"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestHybridHandler_CreateEmployeeHandler(t *testing.T) {
	tests := []struct {
		name     string // description of this test case
		employee hybridsystem.Employee
		willpass bool
	}{
		{
			name: "valid name and valid email",
			employee: hybridsystem.Employee{
				Name:  "Akash",
				Email: "akashpaul@gmail.com",
			},
			willpass: true,
		},
		{
			name: "invalid name and valid email",
			employee: hybridsystem.Employee{
				Name:  "",
				Email: "akashpaul@gmail.com",
			},
			willpass: false,
		},
		{
			name: "valid name and invalid email",
			employee: hybridsystem.Employee{
				Name:  "Akash",
				Email: "",
			},
			willpass: false,
		},
		{
			name: "valid name and email without prefix",
			employee: hybridsystem.Employee{
				Name:  "Akash",
				Email: "@gmail.com",
			},
			willpass: false,
		},
		{
			name: "withspace only name and valid email",
			employee: hybridsystem.Employee{
				Name:  "   ",
				Email: "akashpaul@gmail.com",
			},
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
			userBytes, err := json.Marshal(tt.employee)
			if err != nil {
				log.Panic("failed to marshal", err)
			}
			buffer := bytes.NewBuffer(userBytes)
			r := httptest.NewRequest(http.MethodPost, "/employees", buffer)
			w := httptest.NewRecorder()

			handler.CreateEmployeeHandler(w, r)

			if tt.willpass {
				if w.Code != http.StatusCreated {
					t.Fatalf("Expected ok status , got %d", w.Code)

					var employee hybridsystem.Employee
					if err := json.NewDecoder(w.Body).Decode(&employee); err != nil {
						t.Fatalf("Failed to decode response : %v", err)
					}
					if employee.Name != tt.employee.Name {
						t.Fatalf("Expected name %s , got %s", tt.employee.Name, employee.Name)
					}
					if employee.Email != tt.employee.Email {
						t.Fatalf("Expected email %s , got %s", tt.employee.Email, employee.Email)
					}
					if employee.ID == 0 {
						t.Fatalf("Expected non zero ID")
					}
				}
			} else {
				if w.Code != http.StatusBadRequest {
					t.Fatalf("Expected not ok status , got %d", w.Code)

				}
			}
		})
	}
}

func TestHybridHandler_CreateStudentHandler(t *testing.T) {
	tests := []struct {
		name     string // description of this test case
		student  hybridsystem.Student
		willpass bool
	}{
		{
			name: "valid name and valid email",
			student: hybridsystem.Student{
				Name:  "Akash",
				Email: "akashpaul@gmail.com",
			},
			willpass: true,
		},
		{
			name: "invalid name and valid email",
			student: hybridsystem.Student{
				Name:  "",
				Email: "akashpaul@gmail.com",
			},
			willpass: false,
		},
		{
			name: "valid name and invalid email",
			student: hybridsystem.Student{
				Name:  "Akash",
				Email: "",
			},
			willpass: false,
		},
		{
			name: "valid name and email without prefix",
			student: hybridsystem.Student{
				Name:  "akash",
				Email: "@gmail.com",
			},
			willpass: false,
		},
		{
			name: "Withspace name and valid email",
			student: hybridsystem.Student{
				Name:  "   ",
				Email: "Akashpaul@gmail.com",
			},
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
			userBytes, err := json.Marshal(tt.student)
			if err != nil {
				log.Panic("Failed to marshal", err)
			}
			buffer := bytes.NewBuffer(userBytes)
			r := httptest.NewRequest(http.MethodPost, "/students", buffer)
			w := httptest.NewRecorder()
			handler.CreateStudentHandler(w, r)

			if tt.willpass {
				if w.Code != http.StatusCreated {
					t.Fatalf("Expected status , got %d", w.Code)
				}
				var student hybridsystem.Student
				if err := json.NewDecoder(w.Body).Decode(&student); err != nil {
					t.Fatalf("Failed to decode response : %v", err)
				}
				if student.Name != tt.student.Name {
					t.Fatalf("Expected name %s , got %s", tt.student.Name, student.Name)
				}
				if student.Email != tt.student.Email {
					t.Fatalf("Expected email %s , got %s", tt.student.Email, student.Email)
				}
				if student.ID.IsZero() {
					t.Fatalf("Expected non zero id ")
				}
			} else {
				if w.Code != http.StatusBadRequest {
					t.Fatalf("Expected status , got %d", w.Code)
				}
			}
		})
	}
}
