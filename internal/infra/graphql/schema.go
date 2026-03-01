package graphql

import (
	"github.com/graphql-go/graphql"
	"github.com/pedrosilvafrontend/clean-architecture/internal/usecase"
)

func NewSchema(listUC *usecase.ListOrdersUseCase) (graphql.Schema, error) {

	orderType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Order",
		Fields: graphql.Fields{
			"id":    &graphql.Field{Type: graphql.String},
			"price": &graphql.Field{Type: graphql.Float},
			"tax":   &graphql.Field{Type: graphql.Float},
		},
	})

	rootQuery := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"ListOrders": &graphql.Field{
				Type: graphql.NewList(orderType),
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					return listUC.Execute()
				},
			},
		},
	})

	return graphql.NewSchema(graphql.SchemaConfig{
		Query: rootQuery,
	})
}
