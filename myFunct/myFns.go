package myfunct

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

// HeaderInfo defines branding details for the site
// such as logo and website name
// Used to populate templates
// Example: {WebName: "MySchool", WebLogo: "logo.png"}
type HeaderInfo struct {
	WebName string
	WebLogo string
}

// CurrentUser defines an authenticated system user
// Includes access group and login credentials
type CurrentUser struct {
	UserId    int
	UserName  string
	PassWord  string
	UserGroup int
}

// RefAcc2 is a two-column string record
// Ideal for dropdowns and short key-value rows
type RefAcc2 struct {
	Ref1 string `json:"ref1"`
	Ref2 string `json:"ref2"`
}

// RefAcc6 is a six-column record for student-level or minimal financial rows
type RefAcc6 struct {
	Ref1 string `json:"ref1"`
	Ref2 string `json:"ref2"`
	Ref3 string `json:"ref3"`
	Ref4 string `json:"ref4"`
	Ref5 string `json:"ref5"`
	Ref6 string `json:"ref6"`
}

// RefAcc15 holds up to 15 fields used in moderately wide tables
type RefAcc15 struct {
	Ref1  string `json:"ref1"`
	Ref2  string `json:"ref2"`
	Ref3  string `json:"ref3"`
	Ref4  string `json:"ref4"`
	Ref5  string `json:"ref5"`
	Ref6  string `json:"ref6"`
	Ref7  string `json:"ref7"`
	Ref8  string `json:"ref8"`
	Ref9  string `json:"ref9"`
	Ref10 string `json:"ref10"`
	Ref11 string `json:"ref11"`
	Ref12 string `json:"ref12"`
	Ref13 string `json:"ref13"`
	Ref14 string `json:"ref14"`
	Ref15 string `json:"ref15"`
}

// RefAcc20 holds up to 22 fields, for wide rows like fee bills or results
type RefAcc20 struct {
	Ref1  string `json:"ref1"`
	Ref2  string `json:"ref2"`
	Ref3  string `json:"ref3"`
	Ref4  string `json:"ref4"`
	Ref5  string `json:"ref5"`
	Ref6  string `json:"ref6"`
	Ref7  string `json:"ref7"`
	Ref8  string `json:"ref8"`
	Ref9  string `json:"ref9"`
	Ref10 string `json:"ref10"`
	Ref11 string `json:"ref11"`
	Ref12 string `json:"ref12"`
	Ref13 string `json:"ref13"`
	Ref14 string `json:"ref14"`
	Ref15 string `json:"ref15"`
	Ref16 string `json:"ref16"`
	Ref17 string `json:"ref17"`
	Ref18 string `json:"ref18"`
	Ref19 string `json:"ref19"`
	Ref20 string `json:"ref20"`
	Ref21 string `json:"ref21"`
	Ref22 string `json:"ref22"`
}

func ConnectDB() (*sql.DB, error) {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	DbHost := os.Getenv("DB_HOST")
	DbPort := os.Getenv("DB_PORT")
	DbUser := os.Getenv("DB_USER")
	DbPassword := os.Getenv("DB_PASSWORD")

	DbName := os.Getenv(("DB_NAME"))
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", DbUser, DbPassword, DbHost, DbPort, DbName)
	return sql.Open("mysql", dsn)
}

func AuthenticateUser(username, password string) int {
	db, err := ConnectDB()
	if err != nil {
		fmt.Println("DB connection error:", err)
		return 0
	}
	defer db.Close()

	query := `SELECT Nu, UserID, Pword, Gid, CONCAT(FName, ' ', LName) FROM sm_users WHERE UserID = ?`
	row := db.QueryRow(query, username)

	var id int
	var dbUser, dbPass, userGroup, fullName string
	err = row.Scan(&id, &dbUser, &dbPass, &userGroup, &fullName)
	if err != nil {
		fmt.Println("Query error:", err)
		return 0
	}

	err = bcrypt.CompareHashAndPassword([]byte(dbPass), []byte(password))
	if err != nil {
		// Password does not match
		return 0
	}

	return id
}

func FetchRefAcc2(query string) []RefAcc2 {
	return queryRefAcc2(query)
}

func FetchRefAcc6(query string) []RefAcc6 {
	return queryRefAcc6(query)
}

func FetchRefAcc15(query string) []RefAcc15 {
	return queryRefAcc15(query)
}

func FnREf15(query string) []RefAcc15 {
	return queryRefAcc15(query)
}

func FetchRefAcc20(query string) []RefAcc20 {
	return queryRefAcc20(query)
}

func queryRefAcc2(sqlQuery string) []RefAcc2 {
	db, err := ConnectDB()
	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer db.Close()

	rows, err := db.Query(sqlQuery)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer rows.Close()

	var results []RefAcc2
	for rows.Next() {
		var item RefAcc2
		if err := rows.Scan(&item.Ref1, &item.Ref2); err == nil {
			results = append(results, item)
		}
	}
	return results
}

func queryRefAcc6(sqlQuery string) []RefAcc6 {
	db, err := ConnectDB()
	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer db.Close()

	rows, err := db.Query(sqlQuery)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer rows.Close()

	var results []RefAcc6
	for rows.Next() {
		var item RefAcc6
		if err := rows.Scan(&item.Ref1, &item.Ref2, &item.Ref3, &item.Ref4, &item.Ref5, &item.Ref6); err == nil {
			results = append(results, item)
		}
	}
	return results
}

func queryRefAcc15(sqlQuery string) []RefAcc15 {
	db, err := ConnectDB()
	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer db.Close()

	rows, err := db.Query(sqlQuery)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer rows.Close()

	var results []RefAcc15
	for rows.Next() {
		var item RefAcc15
		if err := rows.Scan(
			&item.Ref1, &item.Ref2, &item.Ref3, &item.Ref4, &item.Ref5,
			&item.Ref6, &item.Ref7, &item.Ref8, &item.Ref9, &item.Ref10,
			&item.Ref11, &item.Ref12, &item.Ref13, &item.Ref14, &item.Ref15,
		); err == nil {
			results = append(results, item)
		}
	}
	return results
}

func queryRefAcc20(sqlQuery string) []RefAcc20 {
	db, err := ConnectDB()
	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer db.Close()

	rows, err := db.Query(sqlQuery)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer rows.Close()

	var results []RefAcc20
	for rows.Next() {
		var item RefAcc20
		if err := rows.Scan(
			&item.Ref1, &item.Ref2, &item.Ref3, &item.Ref4, &item.Ref5,
			&item.Ref6, &item.Ref7, &item.Ref8, &item.Ref9, &item.Ref10,
			&item.Ref11, &item.Ref12, &item.Ref13, &item.Ref14, &item.Ref15,
			&item.Ref16, &item.Ref17, &item.Ref18, &item.Ref19, &item.Ref20,
			&item.Ref21, &item.Ref22,
		); err == nil {
			results = append(results, item)
		}
	}
	return results
}
