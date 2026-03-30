// internal/graphql/resolver.go
package graphql

import "clean-architecture/internal/usecase"

type Resolver struct {
	ListOrdersUseCase *usecase.ListOrdersUseCase
}

func (r *Resolver) ListOrders() ([]map[string]interface{}, error) {
	orders, err := r.ListOrdersUseCase.Execute()
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	for _, o := range orders {
		result = append(result, map[string]interface{}{
			"id":    o.ID,
			"price": o.Price,
			"tax":   o.Tax,
			"final": o.Final,
		})
	}
	return result, nil
}
