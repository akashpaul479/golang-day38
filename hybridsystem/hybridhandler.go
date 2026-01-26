package hybridsystem

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Employee struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Student struct {
	ID    primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Name  string             `json:"name" bson:"name"`
	Email string             `json:"email" bson:"email"`
}
type MysqlInstance struct {
	DB *sql.DB
}
type RedisInstance struct {
	Client *redis.Client
}
type MongoDBInstance struct {
	Mongo   *mongo.Client
	DB      *mongo.Database
	Student *mongo.Collection
}
type HybridHandler struct {
	MySQl   *MysqlInstance
	Redis   *RedisInstance
	MongoDB *MongoDBInstance
	Ctx     context.Context
}

func ConnectMySQL() (*MysqlInstance, error) {
	db, err := sql.Open("mysql", os.Getenv("MYSQL_DSN"))
	if err != nil {
		panic(err)
	}
	return &MysqlInstance{DB: db}, nil
}

func ConnectRedis() (*RedisInstance, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
		DB:   0,
	})
	return &RedisInstance{Client: rdb}, nil
}

func ConnectMongoDB() (*MongoDBInstance, error) {
	ClientOptions := options.Client().ApplyURI(os.Getenv("MONGO_URI"))
	client, err := mongo.NewClient(ClientOptions)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	err = client.Connect(ctx)
	if err != nil {
		return nil, err
	}
	db := client.Database(os.Getenv("MONGO_DB"))
	return &MongoDBInstance{
		Mongo:   client,
		DB:      db,
		Student: db.Collection("students"),
	}, nil
}

// Background utilities
// Logging (goroutine-safe)
func LogActivity(action, actor string) {
	log.Printf("[LOG] %s by %s at %s\n", action, actor, time.Now())
}

// Audit trail
func AuditLog(action, entity string, id any, actor string) {
	log.Printf("[AUDIT] action=%s entity=%s id=%v actor=%s time=%s\n", action, entity, id, actor, time.Now())
}

// main func
func HybridSystem() {
	godotenv.Load()
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatalf("JWT_SECRET is not set or empty")

	}
	SecretKey = []byte(secret)

	redisInstance, err := ConnectRedis()
	if err != nil {
		panic(err)
	}
	mySqlInstance, err := ConnectMySQL()
	if err != nil {
		panic(err)
	}
	mongoDBInstance, err := ConnectMongoDB()
	if err != nil {
		panic(err)
	}
	handler := &HybridHandler{Redis: redisInstance, MySQl: mySqlInstance, MongoDB: mongoDBInstance, Ctx: context.Background()}

	r := mux.NewRouter()

	r.HandleFunc("/login", LoginHandler).Methods("POST")
	r.HandleFunc("/refresh", RefreshHandler).Methods("POST")
	r.HandleFunc("/logout", LogoutHandler).Methods("POST")

	// employees handler
	r.HandleFunc("/employees", handler.CreateEmployeeHandler).Methods("POST")
	r.HandleFunc("/employees/{id}", handler.GetEmployeeHandler).Methods("GET")
	r.HandleFunc("/employees/{id}", handler.UpdateEmployeeHandler).Methods("PUT")
	r.HandleFunc("/employees/{id}", handler.DeleteEmployeeHandler).Methods("DELETE")

	// students handler
	r.HandleFunc("/students", handler.CreateStudentHandler).Methods("POST")
	r.HandleFunc("/students/{id}", handler.GetStudentHandler).Methods("GET")
	r.HandleFunc("/students/{id}", handler.UpdateStudentHandler).Methods("PUT")
	r.HandleFunc("/students/{id}", handler.DeleteStudentHandler).Methods("DELETE")

	fmt.Println("Server running on port:8080")
	http.ListenAndServe(":8080", r)
}
