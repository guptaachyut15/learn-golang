package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Netflix struct {
	ID      primitive.ObjectID `json:"_id ommitempty" bson:"_id ommitempty"`
	Movie   string             `json:"movieName"`
	Watched bool               `json:"watched"`
}
