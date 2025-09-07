package middleware

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gorilla/mux"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// response format
type response struct {
	ID      int64  `json:"id,omitempty"`
	Message string `json:"message,omitempty"`
}

// create connection with postgres db
func createConnection() *sql.DB {
	// load .env file
	err := godotenv.Load(".env")

	if err != nil {
		log.Fatalf("Error loading .env file")
	}

	// Open the connection
	db, err := sql.Open("postgres", os.Getenv("POSTGRES_URL"))

	if err != nil {
		panic(err)
	}

	// check the connection
	err = db.Ping()

	if err != nil {
		panic(err)
	}

	fmt.Println("Successfully connected!")
	// return the connection
	return db
}

// Createproduct create a product in the postgres db
func Createproduct(w http.ResponseWriter, r *http.Request) {

	// create an empty product of type models.product
	var product models.product

	// decode the json request to product
	err := json.NewDecoder(r.Body).Decode(&product)

	if err != nil {
		log.Fatalf("Unable to decode the request body.  %v", err)
	}

	// call insert product function and pass the product
	insertID := insertproduct(product)

	// format a response object
	res := response{
		ID:      insertID,
		Message: "product created successfully",
	}

	// send the response
	json.NewEncoder(w).Encode(res)
}

// Getproduct will return a single product by its id
func Getproduct(w http.ResponseWriter, r *http.Request) {
	// get the productID from the request params, key is "id"
	params := mux.Vars(r)

	// convert the id type from string to int
	id, err := strconv.Atoi(params["id"])

	if err != nil {
		log.Fatalf("Unable to convert the string into int.  %v", err)
	}

	// call the getproduct function with product id to retrieve a single product
	product, err := getproduct(int64(id))

	if err != nil {
		log.Fatalf("Unable to get product. %v", err)
	}

	// send the response
	json.NewEncoder(w).Encode(product)
}

// GetAllproduct will return all the products
func GetAllproduct(w http.ResponseWriter, r *http.Request) {

	// get all the products in the db
	products, err := getAllproducts()

	if err != nil {
		log.Fatalf("Unable to get all product. %v", err)
	}

	// send all the products as response
	json.NewEncoder(w).Encode(products)
}

// Updateproduct update product's detail in the postgres db
func Updateproduct(w http.ResponseWriter, r *http.Request) {

	// get the productID from the request params, key is "id"
	params := mux.Vars(r)

	// convert the id type from string to int
	id, err := strconv.Atoi(params["id"])

	if err != nil {
		log.Fatalf("Unable to convert the string into int.  %v", err)
	}

	// create an empty product of type models.product
	var product models.product

	// decode the json request to product
	err = json.NewDecoder(r.Body).Decode(&product)

	if err != nil {
		log.Fatalf("Unable to decode the request body.  %v", err)
	}

	// call update product to update the product
	updatedRows := updateproduct(int64(id), product)

	// format the message string
	msg := fmt.Sprintf("product updated successfully. Total rows/record affected %v", updatedRows)

	// format the response message
	res := response{
		ID:      int64(id),
		Message: msg,
	}

	// send the response
	json.NewEncoder(w).Encode(res)
}

// Deleteproduct delete product's detail in the postgres db
func Deleteproduct(w http.ResponseWriter, r *http.Request) {

	// get the productID from the request params, key is "id"
	params := mux.Vars(r)

	// convert the id in string to int
	id, err := strconv.Atoi(params["id"])

	if err != nil {
		log.Fatalf("Unable to convert the string into int.  %v", err)
	}

	// call the deleteproduct, convert the int to int64
	deletedRows := deleteproduct(int64(id))

	// format the message string
	msg := fmt.Sprintf("product updated successfully. Total rows/record affected %v", deletedRows)

	// format the reponse message
	res := response{
		ID:      int64(id),
		Message: msg,
	}

	// send the response
	json.NewEncoder(w).Encode(res)
}

// ------------------------- handler functions ----------------
// insert one product in the DB
func insertproduct(product models.product) int64 {
	db := createConnection()
	defer db.Close()
	sqlStatement := `INSERT INTO products (name, price, company) VALUES ($1, $2, $3) RETURNING productID`

	var id int64

	err := db.QueryRow(sqlStatement, product.Name, product.Price, product.Company).Scan(&id)

	if err != nil {
		log.Fatalf("Unable to execute the query. %v", err)
	}

	fmt.Printf("Inserted a single record %v", id)
	return id
}

func getproduct(id int64) (models.product, error) {
	// create the postgres db connection
	db := createConnection()

	// close the db connection
	defer db.Close()

	// create a product of models.product type
	var product models.product

	// create the select sql query
	sqlStatement := `SELECT * FROM products WHERE productID=$1`

	// execute the sql statement
	row := db.QueryRow(sqlStatement, id)

	// unmarshal the row object to product
	err := row.Scan(&product.productID, &product.Name, &product.Price, &product.Company)

	switch err {
	case sql.ErrNoRows:
		fmt.Println("No rows were returned!")
		return product, nil
	case nil:
		return product, nil
	default:
		log.Fatalf("Unable to scan the row. %v", err)
	}

	// return empty product on error
	return product, err
}

// get one product from the DB by its productID
func getAllproducts() ([]models.product, error) {
	// create the postgres db connection
	db := createConnection()

	// close the db connection
	defer db.Close()

	var products []models.product

	// create the select sql query
	sqlStatement := `SELECT * FROM products`

	// execute the sql statement
	rows, err := db.Query(sqlStatement)

	if err != nil {
		log.Fatalf("Unable to execute the query. %v", err)
	}

	// close the statement
	defer rows.Close()

	// iterate over the rows
	for rows.Next() {
		var product models.product

		// unmarshal the row object to product
		err = rows.Scan(&product.productID, &product.Name, &product.Price, &product.Company)

		if err != nil {
			log.Fatalf("Unable to scan the row. %v", err)
		}

		// append the product in the products slice
		products = append(products, product)

	}

	// return empty product on error
	return products, err
}

// update product in the DB
func updateproduct(id int64, product model.product) int64 {

	// create the postgres db connection
	db := createConnection()

	// close the db connection
	defer db.Close()

	// create the update sql query
	sqlStatement := `UPDATE products SET name=$2, price=$3, company=$4 WHERE productID=$1`

	// execute the sql statement
	res, err := db.Exec(sqlStatement, id, product.Name, product.Price, product.Company)

	if err != nil {
		log.Fatalf("Unable to execute the query. %v", err)
	}

	// check how many rows affected
	rowsAffected, err := res.RowsAffected()

	if err != nil {
		log.Fatalf("Error while checking the affected rows. %v", err)
	}

	fmt.Printf("Total rows/record affected %v", rowsAffected)

	return rowsAffected
}

// delete product in the DB
func deleteproduct(id int64) int64 {

	// create the postgres db connection
	db := createConnection()

	// close the db connection
	defer db.Close()

	// create the delete sql query
	sqlStatement := `DELETE FROM products WHERE productID=$1`

	// execute the sql statement
	res, err := db.Exec(sqlStatement, id)

	if err != nil {
		log.Fatalf("Unable to execute the query. %v", err)
	}

	// check how many rows affected
	rowsAffected, err := res.RowsAffected()

	if err != nil {
		log.Fatalf("Error while checking the affected rows. %v", err)
	}

	fmt.Printf("Total rows/record affected %v", rowsAffected)

	return rowsAffected
}
