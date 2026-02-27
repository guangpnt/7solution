package util

import (
	db "7solution/internal/database"
	"context"
	"fmt"
)

func CountUsers(ctx context.Context) {
	count, err := db.GetCoreDB().User.Count(ctx)
	if err != nil {
		fmt.Printf("Error counting users: %v\n", err)
		return
	}

	fmt.Printf("Counting users... : %d\n", count)
}
