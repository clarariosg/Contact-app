package main

import (
	"contact-app/archiver"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func main() {
	log.Printf("Arrancando servidor de contact-app...")
	http.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/", get_login_handler)

	http.HandleFunc("GET /contacts", get_contacts_handler)
	http.HandleFunc("GET /contacts/new", get_add_contact_handler)
	http.HandleFunc("GET /contacts/{id}/view", get_contacts_details_handler)
	http.HandleFunc("GET /contacts/{id}/edit", get_edit_contact_handler)
	http.HandleFunc("GET /contacts/{id}/email", get_validate_email_handler)
	http.HandleFunc("GET /contacts/count", get_contacts_count_handler)
	http.HandleFunc("GET /contacts/archive", get_archive_status_handler)
	http.HandleFunc("GET /contacts/archive/file", get_archive_content_handler)

	http.HandleFunc("GET /api/v1/contacts", get_json_contacts_handler)
	http.HandleFunc("POST /api/v1/contacts", post_json_contacts_new_handler)
	http.HandleFunc("GET /api/v1/contacts/{id}", get_json_contacts_view_handler)
	http.HandleFunc("PUT /api/v1/contacts/{id}", put_json_contacts_edit_handler)
	http.HandleFunc("DELETE /api/v1/contacts/{id}", delete_json_contacts_handler)

	http.HandleFunc("POST /contacts/new", post_add_contact_handler)
	http.HandleFunc("POST /contacts/{id}/edit", post_edit_contact_handler)
	http.HandleFunc("POST /contacts/archive", post_start_archive_handler)

	http.HandleFunc("DELETE /contacts/{id}", delete_contact_handler)
	http.HandleFunc("DELETE /contacts", delete_all_contact_handler)
	http.HandleFunc("DELETE /contacts/archive", delete_contact_archive_handler)
	
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Printf("Error al arrancar el servidor: ", err)
	}
}

func get_login_handler(w http.ResponseWriter, r *http.Request) {
	plantilla := layout(login()) 
	err := plantilla.Render(r.Context(), w)
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
}

func get_contacts_handler(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("q")
	page_string := r.URL.Query().Get("page")

	var list []Contact

	if search != "" {
		// Itera por la lista de contactos y encuentra los que contienen el término de búsqueda en primer
		// nombre, apellido, email o telefono
		for _, c := range contactList {
			if strings.Contains(strings.ToLower(c.First), strings.ToLower(search)) ||
				strings.Contains(strings.ToLower(c.Last), strings.ToLower(search)) ||
				strings.Contains(strings.ToLower(c.Email), strings.ToLower(search)) ||
				strings.Contains(strings.ToLower(c.Phone), strings.ToLower(search)) {
				list = append(list, c)
			}
		}
	} else {
		list = contactList
	}

	page := 1
	// Si el query param de page no está vacio, se castea a int y si no da error se usa para paginacion
	if page_string != "" {
		page_number, err := strconv.Atoi(page_string)
		if err != nil {
			http.Error(w, "Error", http.StatusInternalServerError)
			return
		}
		page = page_number
	}

	page_contacts := paginate_contacts(list, page, 10)

	if r.Header.Get("HX-Trigger") == "search" {
		plantilla := rows(page_contacts)
		err := plantilla.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Error", http.StatusInternalServerError)
			return
		}
		return
	}

	plantilla := layout(contacts(page_contacts, search, page, archiver.Get()))
	err := plantilla.Render(r.Context(), w)
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
}

func get_add_contact_handler(w http.ResponseWriter, r *http.Request) {
	var contact Contact
	plantilla := layout(new(contact))
	err := plantilla.Render(r.Context(), w)
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
}

func post_add_contact_handler(w http.ResponseWriter, r *http.Request) {
	first := r.FormValue("first_name")
	last := r.FormValue("last_name")
	email := r.FormValue("email")
	phone := r.FormValue("phone")
	favorite := r.FormValue("favorite") == "true"

	var contact Contact

	contact.ID = len(contactList) + 1
	contact.First = first
	contact.Last = last
	contact.Email = email
	contact.Phone = phone
	contact.Favorite = favorite

	contactList = append(contactList, contact)
	http.Redirect(w, r, "/contacts", http.StatusSeeOther)
}

func get_contacts_details_handler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	id_number, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
	contact := search_contact_by_id(id_number)
	if contact == nil {
		http.NotFound(w, r)
		return
	}

	var previous_contact *Contact
	var next_contact *Contact

	for i := range contactList {
		if contactList[i].ID == id_number {
			if i > 0 {
				previous_contact = &contactList[i-1]
			}

			if i < len(contactList)-1 {
				next_contact = &contactList[i+1]
			}

			break
		}
	}

	plantilla := layout(view(*contact, previous_contact, next_contact))
	err1 := plantilla.Render(r.Context(), w)
	if err1 != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
}

func get_edit_contact_handler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	id_number, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
	contact := search_contact_by_id(id_number)
	if contact == nil {
		http.NotFound(w, r)
		return
	}
	plantilla := layout(edit(*contact))
	err1 := plantilla.Render(r.Context(), w)
	if err1 != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
}

func post_edit_contact_handler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	id_number, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
	contact := search_contact_by_id(id_number)
	if contact == nil {
		http.NotFound(w, r)
		return
	}

	contact.First = r.FormValue("first_name")
	contact.Last = r.FormValue("last_name")
	contact.Phone = r.FormValue("phone")
	contact.Email = r.FormValue("email")
	contact.Favorite = r.FormValue("favorite") == "true"

	http.Redirect(w, r, "/contacts", http.StatusSeeOther)
}

func delete_contact_handler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	id_number, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
	deleted := delete_contact_by_id(id_number)
	if deleted == false {
		http.NotFound(w, r)
		return
	}
	if r.Header.Get("HX-Trigger") == "delete-btn" {
		w.Header().Set("HX-Redirect", "/contacts")
		w.WriteHeader(http.StatusSeeOther)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func get_validate_email_handler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	id_number, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
	contact := search_contact_by_id(id_number)
	if contact == nil {
		http.NotFound(w, r)
		return
	}

	contact_to_validate := *contact
	contact_to_validate.Email = r.URL.Query().Get("email")

	email_error := validate_email(id_number, contact_to_validate.Email)

	w.Write([]byte(email_error))
}

func get_contacts_count_handler(w http.ResponseWriter, r *http.Request) {
	count := len(contactList)
	fmt.Fprintf(w, "(%d total Contacts)", count)
}

func delete_all_contact_handler(w http.ResponseWriter, r *http.Request) {
	var ids_a_eliminar []int
	ids_query := r.URL.Query()["selected_contact_ids"]

	for _, id := range ids_query {
		id_to_number, err := strconv.Atoi(id)
		if err != nil {
			http.Error(w, "Invalid contact id", http.StatusBadRequest)
			return
		}
		ids_a_eliminar = append(ids_a_eliminar, id_to_number)
	}

	for _, contact_id := range ids_a_eliminar {
		deleted := delete_contact_by_id(contact_id)
		if !deleted {
			http.NotFound(w, r)
			return
		}
	}
	page := 1

	page_contacts := paginate_contacts(contactList, page, 10)

	plantilla := layout(contacts(page_contacts, "", 1, archiver.Get()))
	err := plantilla.Render(r.Context(), w)
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
}

func post_start_archive_handler(w http.ResponseWriter, r *http.Request) {
	archiver := archiver.Get()
	archiver.Run()

	plantilla := archive_ui(archiver)
	err := plantilla.Render(r.Context(), w)
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
}

func get_archive_status_handler(w http.ResponseWriter, r *http.Request) {
	archiver := archiver.Get()
	plantilla := archive_ui(archiver)
	err := plantilla.Render(r.Context(), w)
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
}

func get_archive_content_handler(w http.ResponseWriter, r *http.Request) {
	archiver := archiver.Get()
	data := archiver.Archive_file(contactList)
	if data == nil {
		http.Error(w, "Failed to archive contact list", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", "attachment; filename=\"contacts.json\"")
	_, err := w.Write(data.([]byte))
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
}

func delete_contact_archive_handler(w http.ResponseWriter, r *http.Request) {
	archiver := archiver.Get()
	archiver.Reset()
	plantilla := archive_ui(archiver)
	err := plantilla.Render(r.Context(), w)
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
}

func get_json_contacts_handler(w http.ResponseWriter, r *http.Request) {
	contacts_set := contactList
	response := map[string]any{
		"contacts": contacts_set,
	}
	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
}

func post_json_contacts_new_handler(w http.ResponseWriter, r *http.Request) {
	contact := Contact{
		First: r.FormValue("first_name"),
		Last:  r.FormValue("last_name"),
		Phone: r.FormValue("phone"),
		Email: r.FormValue("email"),
	}

	validationErrors := map[string]string{}

	message := validate_email(0, contact.Email)
	if message != "" {
		validationErrors["email"] = message
	}

	w.Header().Set("Content-Type", "application/json")

	if len(validationErrors) > 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"errors": validationErrors,
		})
		return
	}

	nextID := 1
	for _, existing := range contactList {
		if existing.ID >= nextID {
			nextID = existing.ID + 1
		}
	}

	contact.ID = nextID
	contactList = append(contactList, contact)
	w.WriteHeader(http.StatusCreated)

	err := json.NewEncoder(w).Encode(contact)
	if err != nil {
		// The response has already started, so log the error.
		log.Printf("encoding new contact response: %v", err)
	}
}

func get_json_contacts_view_handler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	id_number, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Error", http.StatusBadRequest)
		return
	}
	contact := search_contact_by_id(id_number)
	if contact == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")

	err1 := json.NewEncoder(w).Encode(contact)
	if err1 != nil {
		log.Printf("encoding contact response: %v", err)
	}
}

func put_json_contacts_edit_handler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	id_number, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Error", http.StatusBadRequest)
		return
	}
	contact := search_contact_by_id(id_number)
	if contact == nil {
		http.NotFound(w, r)
		return
	}

	first := r.FormValue("first_name")
	last := r.FormValue("last_name")
	email := r.FormValue("email")
	phone := r.FormValue("phone")

	w.Header().Set("Content-Type", "application/json")

	message := validate_email(id_number, email)
	if message != "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"errors": map[string]string{
				"email": message,
			},
		})
		return
	}

	contact.First = first
	contact.Last = last
	contact.Email = email
	contact.Phone = phone

	err1 := json.NewEncoder(w).Encode(contact)
	if err1 != nil {
		log.Printf("encoding contact response: %v", err)
	}
}

func delete_json_contacts_handler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	id_number, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Error", http.StatusBadRequest)
		return
	}
	deleted := delete_contact_by_id(id_number)
	if deleted == false {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(map[string]bool{
		"success": true})
	if err != nil {
		log.Printf("encoding delete response: %v", err)
	}
}
