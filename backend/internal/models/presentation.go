package models

import "go.mongodb.org/mongo-driver/v2/bson"

type Presentation struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    bson.ObjectID `bson:"user_id" json:"user_id"`
	Title     string        `bson:"title" json:"title"`
	HtmlCode  string        `bson:"html_code" json:"html_code"`
	CreatedAt int64         `bson:"created_at" json:"created_at"`
}

type SavePresentationRequest struct {
	Title    string `json:"title" binding:"required"`
	HtmlCode string `json:"html_code" binding:"required"`
}
