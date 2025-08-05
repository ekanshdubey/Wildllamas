package graph

import "ekansh/graph/model"

type Resolver struct {
	Users     []*model.User
	Llamas    []*model.Llama
	Sightings []*model.Sighting
}