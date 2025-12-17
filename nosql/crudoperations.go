package nosql

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoInstance struct {
	Client *mongo.Client
	DB     *mongo.Database
}

func ContentDB() (*MongoInstance, error) {
	clientOptions := options.Client().ApplyURI(os.Getenv("MONGO_URI"))
	client, err := mongo.NewClient(clientOptions)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = client.Connect(ctx)
	if err != nil {
		return nil, err
	}
	log.Println("Connected to mongo DB!")
	db := client.Database(os.Getenv("DB_NAME"))
	return &MongoInstance{
		Client: client,
		DB:     db,
	}, nil
}

type Student struct {
	ID    primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Name  string             `json:"name" bson:"name"`
	Age   int                `json:"age" bson:"age"`
	Email string             `json:"email" bson:"email"`
}

type StudentHandler struct {
	Mongo *MongoInstance
}

func (h *StudentHandler) Createstudent(w http.ResponseWriter, r *http.Request) {
	var student Student
	_ = json.NewDecoder(r.Body).Decode(&student)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := h.Mongo.DB.Collection("students").InsertOne(ctx, student)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(student)
}
func (h *StudentHandler) GetStudents(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := h.Mongo.DB.Collection("students").Find(ctx, bson.M{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer cursor.Close(ctx)

	var students []Student
	for cursor.Next(ctx) {
		var student Student
		cursor.Decode(&student)
		students = append(students, student)
	}
	json.NewEncoder(w).Encode(students)
}
func (h *StudentHandler) UpdateStudent(w http.ResponseWriter, r *http.Request) {
	var student Student
	_ = json.NewDecoder(r.Body).Decode(&student)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"_id": student.ID}
	update := bson.M{"$set": student}

	_, err := h.Mongo.DB.Collection("students").UpdateOne(ctx, filter, update)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(student)
}
func (h *StudentHandler) DeleteStudent(w http.ResponseWriter, r *http.Request) {
	var student Student
	_ = json.NewDecoder(r.Body).Decode(&student)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := h.Mongo.DB.Collection("students").DeleteOne(ctx, bson.M{"_id": student.ID})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode("Deleted Successfully")
}

func Crudoperation() {
	godotenv.Load()
	MongoInstance, err := ContentDB()
	if err != nil {
		log.Fatal(err)
	}
	StdHandler := &StudentHandler{Mongo: MongoInstance}

	r := mux.NewRouter()
	r.HandleFunc("/students", StdHandler.Createstudent).Methods("POST")
	r.HandleFunc("/students", StdHandler.GetStudents).Methods("GET")
	r.HandleFunc("/students", StdHandler.UpdateStudent).Methods("PUT")
	r.HandleFunc("/students", StdHandler.DeleteStudent).Methods("DELETE")

	log.Println("server running on port 8080")
	http.ListenAndServe(":8080", r)

}
