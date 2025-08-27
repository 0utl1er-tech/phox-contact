package service

import (
	contactv1 "github.com/0utl1er-tech/phox-contact/gen/pb/contact/v1"
	db "github.com/0utl1er-tech/phox-contact/gen/sqlc"
)

type Server struct {
	contactv1.UnimplementedContactServiceServer
	queries db.Queries
}

func NewServer(queries db.Queries) *Server {
	return &Server{queries: queries}
}
