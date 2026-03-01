package graphql

import (
	"encoding/json"
	"net/http"

	"github.com/graphql-go/graphql"
)

func Handler(schema graphql.Schema) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var params struct {
			Query string `json:"query"`
		}
		json.NewDecoder(r.Body).Decode(&params)

		result := graphql.Do(graphql.Params{
			Schema:        schema,
			RequestString: params.Query,
		})

		json.NewEncoder(w).Encode(result)
	}
}
