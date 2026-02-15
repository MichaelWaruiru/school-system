package main

import (
	"fmt"
	"html"
	"log"
	"net/http"
	myfunct "schoolSystem/myFunct"
	"text/template"

	_ "github.com/gorilla/context"
	"github.com/gorilla/sessions"
)

const mpath = 301

var UserId = 0
var Kamp = ""
var Pgs, Pgs2 string
var userName = ""

var store = sessions.NewCookieStore([]byte("mm45sijuirs!!"))
var WebDet = myfunct.HeaderInfo{
	WebName: "Our Website",
	WebLogo: "assets/cologo.png",
}

var files = []string{
	"views/header.gohtml",
	"views/sidemenu.gohtml",
	"views/footer.gohtml",
}

func setSessDur(w http.ResponseWriter, r *http.Request, dur int) {
	session, err := store.Get(r, "session")
	if err == nil {
		session.Options.MaxAge = dur
		_ = session.Save(r, w)
	} else {
		fmt.Println(err)
	}
}

func Index(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != "POST" {
		files := []string{
			"views/index.gohtml",
		}

		ts, err := template.ParseFiles(files...)
		if err != nil {
			log.Print(err.Error())
			http.Error(w, "Internal Server Error ", 500)
			return
		}
		setSessDur(w, r, -1)
		err = ts.ExecuteTemplate(w, "index", WebDet)
		if err != nil {
			log.Print(err.Error())
			http.Error(w, "Internal Server Error ", 500)
		}
	} else {
		r.ParseForm()
		userName = html.EscapeString(r.FormValue("inputusername"))
		if userName == "" {
			setSessDur(w, r, -1)

			http.Redirect(w, r, "/", mpath)
			return
		}
		passWord := html.EscapeString(r.FormValue("inputPassword"))
		if passWord == "" {
			setSessDur(w, r, -1)

			http.Redirect(w, r, "/", mpath)
			return
		}
		var UserId = 0
		UserId = myfunct.AuthenticateUser(userName, passWord)

		if UserId == 0 {
			http.Redirect(w, r, "/", mpath)
			return
		} else {
			session, _ := store.Get(r, "session")
			session.Values["UserId"] = UserId
			session.Values["userName"] = userName
			session.Save(r, w)
			http.Redirect(w, r, "/home", mpath)
			return
		}

	}
}

func Home(w http.ResponseWriter, r *http.Request) {
	setSessDur(w, r, 1440)
	// Pgs takes value of session Pgs1

	if r.URL.Path != "/home" {
		http.NotFound(w, r)
		return
	}
	session, err := store.Get(r, "session")
	if err != nil {
		http.Redirect(w, r, "/", mpath)
		return

	}
	if value, ok := session.Values["UserId"].(int); ok {
		UserId = value
	} else {
		http.Redirect(w, r, "/", mpath)
		return

	}
	if value, ok := session.Values["UserName"].(string); ok {
		userName = value
	}
	_pgs := html.EscapeString(r.FormValue("pgs_"))

	if _pgs != "" {
		session.Values["Pgs1"] = _pgs

	}
	if value, ok := session.Values["Pgs1"].(string); ok {
		Pgs = value
	}

	if Pgs == "" {
		session.Values["Pgs1"] = "1"
		Pgs = "1"

	}
	files = append(files, "views/home.gohtml")

	if Pgs == "1" {
		files = append(files, "views/hm_dashboard.gohtml")
	}

	if Pgs == "2-1" {
		files = append(files, "views/hm_classes.gohtml")
	}

	if Pgs == "2-2" {
		files = append(files, "views/hm_stream.gohtml")
	}

	if Pgs == "2-3" {
		files = append(files, "views/hm_assigned_streams.gohtml")
	}

	if Pgs == "2-4" {
		files = append(files, "views/hm_academic_years.gohtml")
	}

	if Pgs == "2-5" {
		files = append(files, "views/hm_academic_terms.gohtml")
	}

	if Pgs == "2-6" {
		files = append(files, "views/hm_assigned_terms.gohtml")
	}

	if Pgs == "2-7" {
		files = append(files, "views/hm_dormitory.gohtml")
	}

	if Pgs == "3-1" {
		files = append(files, "views/hm_subject_categories.gohtml")
	}

	if Pgs == "3-2" {
		files = append(files, "views/hm_subjects_list.gohtml")
	}

	if Pgs == "3-3" {
		files = append(files, "views/hm_default_grades.gohtml")
	}

	if Pgs == "3-4" {
		files = append(files, "views/hm_class_subjects.gohtml")
	}

	if Pgs == "3-5" {
		files = append(files, "views/hm_subject_grades.gohtml")
	}

	if Pgs == "3-6" {
		files = append(files, "views/hm_results_analysis.gohtml")
	}

	if Pgs == "3-7" {
		files = append(files, "views/hm_combined_results.gohtml")
	}

	if Pgs == "4-1" {
		files = append(files, "views/hm_fee_items.gohtml")
	}

	if Pgs == "4-2" {
		files = append(files, "views/hm_fee_discount.gohtml")
	}

	if Pgs == "4-3" {
		files = append(files, "views/hm_assigned_term_fees.gohtml")
	}

	if Pgs == "4-4" {
		files = append(files, "views/hm_fee_analysis.gohtml")
	}

	if Pgs == "5-1" {
		files = append(files, "views/hm_exams_category.gohtml")
	}

	if Pgs == "5-2" {
		files = append(files, "views/hm_assigned_term_exams.gohtml")
	}

	if Pgs == "5-3" {
		files = append(files, "views/hm_exam_papers.gohtml")
	}

	// if Pgs == "5-4" {
	// 	files = append(files, "views/hm_other_settings.gohtml")
	// }

	if Pgs == "6-1" {
		files = append(files, "views/hm_job_titles.gohtml")
	}

	if Pgs == "6-2" {
		files = append(files, "views/hm_departments.gohtml")
	}

	if Pgs == "6-3" {
		files = append(files, "views/hm_qualifications.gohtml")
	}

	if Pgs == "6-4" {
		files = append(files, "views/hm_benefits.gohtml")
	}

	if Pgs == "6-5" {
		files = append(files, "views/hm_allowances.gohtml")
	}

	if Pgs == "6-6" {
		files = append(files, "views/hm_advances.gohtml")
	}

	if Pgs == "6-7" {
		files = append(files, "views/hm_overtime.gohtml")
	}

	if Pgs == "6-8" {
		files = append(files, "views/hm_other_earnings.gohtml")
	}

	if Pgs == "6-9" {
		files = append(files, "views/hm_other_deductions.gohtml")
	}

	if Pgs == "6-10" {
		files = append(files, "views/hm_unions.gohtml")
	}

	if Pgs == "6-11" {
		files = append(files, "views/hm_loan_agencies.gohtml")
	}

	// if Pgs == "7" {
	// 	files = append(files, "views/hm_info.gohtml")
	// }

	ts, err := template.ParseFiles(files...)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error ", 500)
		return
	}
	m := map[string]interface{}{
		"pgs":      WebDet,
		"Kamp":     Kamp,
		"curMenu":  "1",
		"pgs_":     Pgs,
		"userName": userName,
	}
	err = ts.ExecuteTemplate(w, "home", m)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error ", 500)
	}
}

func Students(w http.ResponseWriter, r *http.Request) {
	setSessDur(w, r, 1440)
	m := map[string]interface{}{
		"pgs":      WebDet,
		"Kamp":     Kamp,
		"curMenu":  "3",
		"userName": userName,
	}
	if r.URL.Path != "/students" {
		http.NotFound(w, r)
		return
	}
	session, err := store.Get(r, "session")
	if err != nil {
		http.Redirect(w, r, "/", mpath)
		return
	}
	if value, ok := session.Values["UserId"].(int); ok {
		UserId = value
	} else {
		http.Redirect(w, r, "/", mpath)
		return
	}
	if value, ok := session.Values["UserName"].(string); ok {
		userName = value
	}
	_pgs := html.EscapeString(r.FormValue("pgs_"))
	if _pgs != "" {
		session.Values["Pgs2"] = _pgs
	}
	if value, ok := session.Values["Pgs2"].(string); ok {
		Pgs = value
	}
	if Pgs == "" {
		session.Values["Pgs2"] = "1"
		Pgs = "1"
	}
	files = append(files, "views/students.gohtml")
	if Pgs == "1" {
		files = append(files, "views/stu_dashboard.gohtml")
		query := "SELECT stNo, AdmiNo, COALESCE(CONCAT(FirstName, ' ', OtherName, ' ', surname), '') AS name, DATE_FORMAT(COALESCE(Admdate, NOW()), '%d-%m-%Y') AS jdate, COALESCE(FEEBAL, '') AS FEEBAL, COALESCE((SELECT CONCAT((SELECT class FROM classes s WHERE s.clid=c.clid), ' ', (SELECT stream FROM streams s WHERE s.strid=c.strid)) FROM clstream c WHERE c.cl=(SELECT cl FROM curclass m WHERE yrs=(SELECT MAX(yrs) FROM curclass k WHERE m.stno=k.stno) AND stno=t.stno LIMIT 1)), '') AS curcls, Gender, IF(Border='True', COALESCE((SELECT Dorm FROM stdorms s WHERE t.DId=s.DId), 'N/A'), '') AS dorm, '', '', '', '', '', '', '' FROM studentdet t ORDER BY AdmiNo;"
		result := myfunct.FnREf15(query)
		m["rws"] = result
	}
	// ... [add additional Pgs cases as needed]
	ts, err := template.ParseFiles(files...)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error ", 500)
		return
	}
	m["pgs_"] = Pgs
	err = ts.ExecuteTemplate(w, "students", m)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error ", 500)
	}
}

func Fees(w http.ResponseWriter, r *http.Request) {
	db, err := myfunct.ConnectDB()
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	rows, err := db.Query("SELECT FeeID, Description, Amount FROM feestrans LIMIT 50")
	if err != nil {
		http.Error(w, "Query failed", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var desc string
		var amount float64
		if err := rows.Scan(&id, &desc, &amount); err == nil {
			fmt.Fprintf(w, "%d: %s - %.2f\n", id, html.EscapeString(desc), amount)
		}
	}
}

func Exams(w http.ResponseWriter, r *http.Request) {
	db, err := myfunct.ConnectDB()
	if err != nil {
		http.Error(w, "DB connection failed", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	rows, err := db.Query("SELECT ExamID, ExamName FROM exams LIMIT 50")
	if err != nil {
		http.Error(w, "Query error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err == nil {
			fmt.Fprintf(w, "%d - %s\n", id, html.EscapeString(name))
		}
	}
}

func Report(w http.ResponseWriter, r *http.Request) {
	setSessDur(w, r, 1440)
	m := map[string]interface{}{
		"pgs":      WebDet,
		"Kamp":     Kamp,
		"curMenu":  "7",
		"userName": userName,
	}
	if r.URL.Path != "/reports" {
		http.NotFound(w, r)
		return
	}
	session, err := store.Get(r, "session")
	if err != nil {
		http.Redirect(w, r, "/", mpath)
		return
	}
	if value, ok := session.Values["UserId"].(int); ok {
		UserId = value
	} else {
		http.Redirect(w, r, "/", mpath)
		return
	}
	if value, ok := session.Values["UserName"].(string); ok {
		userName = value
	}
	_pgs := html.EscapeString(r.FormValue("pgs_"))
	if _pgs != "" {
		session.Values["Pgs6"] = _pgs
	}
	if value, ok := session.Values["Pgs6"].(string); ok {
		Pgs = value
	}
	if Pgs == "" {
		session.Values["Pgs6"] = "1"
		Pgs = "1"
	}
	files = append(files, "views/reports.gohtml")
	if Pgs == "1-1" {
		files = append(files, "views/rpts_fee_payments.gohtml")
		query := "SELECT stNo, AdmiNo, COALESCE(CONCAT(FirstName,' ',OtherName,' ',surname), '') AS name, COALESCE(DATE_FORMAT(Admdate,'%d-%m-%Y'), '') AS jdate, COALESCE((SELECT SUM(COALESCE(DrAmount,0)-COALESCE(CrAmount,0)) FROM feestrans s WHERE t.stNo=s.stNo), '') AS FEEBAL, COALESCE((SELECT CONCAT((SELECT class FROM classes s WHERE s.clid=c.clid), ' ', (SELECT stream FROM streams s WHERE s.strid=c.strid)) FROM clstream c WHERE c.cl=(SELECT cl FROM curclass m WHERE yrs=(SELECT MAX(yrs) FROM curclass k WHERE m.stno=k.stno) AND stno=t.stno LIMIT 1)), '') AS curcls, IF(Border='True', 'Boarder', 'Day Scholer') AS Border, '', '', '', '', '', '', '', '' FROM studentdet t WHERE stno IN (SELECT stno FROM curclass) ORDER BY AdmiNo/1;"
		result := myfunct.FnREf15(query)
		m["rws"] = result
	}
	// ... [add additional Pgs cases as needed]
	ts, err := template.ParseFiles(files...)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error ", 500)
		return
	}
	m["pgs_"] = Pgs
	err = ts.ExecuteTemplate(w, "reports", m)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error ", 500)
	}
}

func HR(w http.ResponseWriter, r *http.Request) {
	db, err := myfunct.ConnectDB()
	if err != nil {
		http.Error(w, "DB connection failed", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	rows, err := db.Query("SELECT EmpID, FullName, Department FROM employees LIMIT 50")
	if err != nil {
		http.Error(w, "Query error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var name, dept string
		if err := rows.Scan(&id, &name, &dept); err == nil {
			fmt.Fprintf(w, "%d - %s (%s)\n", id, html.EscapeString(name), html.EscapeString(dept))
		}
	}
}

func Accounts(w http.ResponseWriter, r *http.Request) {
	db, err := myfunct.ConnectDB()
	if err != nil {
		http.Error(w, "DB connection failed", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	rows, err := db.Query("SELECT TransID, Description, Amount FROM journalappend LIMIT 50")
	if err != nil {
		http.Error(w, "Query error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var desc string
		var amt float64
		if err := rows.Scan(&id, &desc, &amt); err == nil {
			fmt.Fprintf(w, "%d - %s: %.2f\n", id, html.EscapeString(desc), amt)
		}
	}
}

func SystemUsers(w http.ResponseWriter, r *http.Request) {
	db, err := myfunct.ConnectDB()
	if err != nil {
		http.Error(w, "DB connection failed", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	rows, err := db.Query("SELECT Nu, UserID, Gid FROM sm_users LIMIT 100")
	if err != nil {
		http.Error(w, "Query error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var user string
		var gid int
		if err := rows.Scan(&id, &user, &gid); err == nil {
			fmt.Fprintf(w, "%d - %s [Group %d]\n", id, html.EscapeString(user), gid)
		}
	}
}

func main() {
	http.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("assets"))))

	http.HandleFunc("/", Index)
	http.HandleFunc("/home", Home)
	http.HandleFunc("/students", Students)
	http.HandleFunc("/fees", Fees)
	http.HandleFunc("/exams", Exams)
	http.HandleFunc("/hr", HR)
	http.HandleFunc("/acc", Accounts)
	http.HandleFunc("/reports", Report)
	http.HandleFunc("/sysUsers", SystemUsers)

	fmt.Println("Server is running")
	http.ListenAndServe(":8080", nil)
}
