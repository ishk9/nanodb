package main

import (
	"fmt"
	"log"
)

// This is a placeholder example showing how NanoDB will be used
// once the implementation is complete

func main() {
	fmt.Println("NanoDB Basic Usage Example")
	fmt.Println("==========================")
	
	// TODO: Replace with actual NanoDB client once implemented
	fmt.Println("// Connect to NanoDB server")
	fmt.Println("client, err := nanodb.Connect(\"localhost:3306\")")
	fmt.Println("if err != nil {")
	fmt.Println("    log.Fatal(err)")
	fmt.Println("}")
	fmt.Println("defer client.Close()")
	fmt.Println()
	
	fmt.Println("// Create a table")
	fmt.Println("err = client.Exec(`CREATE TABLE users (")
	fmt.Println("    id INT PRIMARY KEY,")
	fmt.Println("    name VARCHAR(100) NOT NULL,")
	fmt.Println("    email VARCHAR(255) UNIQUE,")
	fmt.Println("    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP")
	fmt.Println(")`)")
	fmt.Println()
	
	fmt.Println("// Insert data")
	fmt.Println("result, err := client.Exec(`INSERT INTO users (id, name, email) VALUES (1, 'John Doe', 'john@example.com')`)")
	fmt.Println("if err != nil {")
	fmt.Println("    log.Fatal(err)")
	fmt.Println("}")
	fmt.Println("fmt.Printf(\"Inserted %d rows\\n\", result.RowsAffected())")
	fmt.Println()
	
	fmt.Println("// Query data")
	fmt.Println("rows, err := client.Query(`SELECT * FROM users WHERE id = ?`, 1)")
	fmt.Println("if err != nil {")
	fmt.Println("    log.Fatal(err)")
	fmt.Println("}")
	fmt.Println("defer rows.Close()")
	fmt.Println()
	
	fmt.Println("// Process results")
	fmt.Println("for rows.Next() {")
	fmt.Println("    var id int")
	fmt.Println("    var name, email string")
	fmt.Println("    var createdAt time.Time")
	fmt.Println("    ")
	fmt.Println("    err := rows.Scan(&id, &name, &email, &createdAt)")
	fmt.Println("    if err != nil {")
	fmt.Println("        log.Fatal(err)")
	fmt.Println("    }")
	fmt.Println("    ")
	fmt.Println("    fmt.Printf(\"ID: %d, Name: %s, Email: %s, Created: %s\\n\",")
	fmt.Println("        id, name, email, createdAt.Format(\"2006-01-02 15:04:05\"))")
	fmt.Println("}")
	fmt.Println()
	
	fmt.Println("// Update data")
	fmt.Println("result, err = client.Exec(`UPDATE users SET email = ? WHERE id = ?`, \"newemail@example.com\", 1)")
	fmt.Println("if err != nil {")
	fmt.Println("    log.Fatal(err)")
	fmt.Println("}")
	fmt.Println("fmt.Printf(\"Updated %d rows\\n\", result.RowsAffected())")
	fmt.Println()
	
	fmt.Println("// Delete data")
	fmt.Println("result, err = client.Exec(`DELETE FROM users WHERE id = ?`, 1)")
	fmt.Println("if err != nil {")
	fmt.Println("    log.Fatal(err)")
	fmt.Println("}")
	fmt.Println("fmt.Printf(\"Deleted %d rows\\n\", result.RowsAffected())")
	fmt.Println()
	
	fmt.Println("This example will work once NanoDB is fully implemented!")
}
