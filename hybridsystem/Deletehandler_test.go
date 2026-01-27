package hybridsystem_test

import (
	"context"
	"hybridsystem/hybridsystem"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestHybridHandler_DeleteEmployeeHandler(t *testing.T) {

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

	_, err = handler.MySQl.DB.Exec("INSERT INTO employees (id , name , email) VALUES (1 , 'Akash','akash@gmail.com')" + " ON DUPLICATE KEY UPDATE name='Akash',email='akash@gmail.com'")
	if err != nil {
		t.Fatal("failed to seed MySQL", err)
	}
	tests := []struct {
		name     string // description of this test case
		id       int
		willpass bool
	}{
		{
			name:     "valid id format",
			id:       1,
			willpass: true,
		},
		{
			name:     "invalid id format",
			id:       5437,
			willpass: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodDelete, "/employees/"+strconv.Itoa(tt.id), nil)
			r = mux.SetURLVars(r, map[string]string{"id": strconv.Itoa(tt.id)})
			w := httptest.NewRecorder()

			handler.DeleteEmployeeHandler(w, r)
			if tt.willpass {
				if w.Code != http.StatusOK {
					t.Fatalf("Expected ok status , got %d", w.Code)
				}
				if w.Body.String() != "employee deleted!" {
					t.Fatalf("Expected 'employee deleted', got %s", w.Body.String())
				}
			} else {
				if w.Code == http.StatusOK {
					t.Fatalf("Expected not ok status , got %d", w.Code)
				}
			}

		})
	}
}

func TestHybridHandler_DeleteStudentHandler(t *testing.T) {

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

	tests := []struct {
		name     string // description of this test case
		id       string
		willpass bool
	}{
		{
			name:     "valid id format",
			id:       primitive.NewObjectID().Hex(),
			willpass: true,
		},
		{
			name:     "invalid id format",
			id:       "46534",
			willpass: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.willpass {
				objID, _ := primitive.ObjectIDFromHex(tt.id)
				_, err := handler.MongoDB.Student.InsertOne(context.Background(), hybridsystem.Student{
					ID:    objID,
					Name:  "Akash",
					Email: "akash@gmail.com",
				})
				if err != nil {
					t.Fatal(err)
				}
			}
			r := httptest.NewRequest(http.MethodDelete, "/students/"+tt.id, nil)
			r = mux.SetURLVars(r, map[string]string{"id": tt.id})
			w := httptest.NewRecorder()

			handler.DeleteStudentHandler(w, r)

			if tt.willpass {
				if w.Code != http.StatusOK {
					t.Fatalf("Expected ok status , got %d", w.Code)
				}
				if w.Body.String() != "Student deleted!" {
					t.Fatalf("Expected 'Student deleted' , got %s", w.Body.String())
				}

			} else {
				if w.Code == http.StatusOK {
					t.Fatalf("Expected not ok status , got %d", w.Code)
				}
			}
		})
	}
}
