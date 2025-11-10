package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// Banco de dados em memória
var tasks []Task
var nextID = 1

// helper para CORS
func setCORSHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

// Listar todas as tarefas
func GetTasks(w http.ResponseWriter, r *http.Request) {
	setCORSHeaders(w)
	w.Header().Set("Content-Type", "application/json")

	if tasks == nil {
		tasks = []Task{}
	}
	json.NewEncoder(w).Encode(tasks)
}

// Criar nova tarefa
func CreateTask(w http.ResponseWriter, r *http.Request) {
	setCORSHeaders(w)
	w.Header().Set("Content-Type", "application/json")

	var newTask Task
	if err := json.NewDecoder(r.Body).Decode(&newTask); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if newTask.Title == "" {
		http.Error(w, "Título é obrigatório", http.StatusBadRequest)
		return
	}

	newTask.ID = nextID
	nextID++
	if newTask.Status == "" {
		newTask.Status = "todo"
	}
	tasks = append(tasks, newTask)
	json.NewEncoder(w).Encode(newTask)
}

// Atualizar tarefa
func UpdateTask(w http.ResponseWriter, r *http.Request) {
	setCORSHeaders(w)
	w.Header().Set("Content-Type", "application/json")

	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var updated Task
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	for i, task := range tasks {
		if task.ID == id {
			if updated.Title != "" {
				tasks[i].Title = updated.Title
			}
			if updated.Description != "" {
				tasks[i].Description = updated.Description
			}
			if updated.Status != "" {
				tasks[i].Status = updated.Status
			}
			json.NewEncoder(w).Encode(tasks[i])
			return
		}
	}

	http.Error(w, "Tarefa não encontrada", http.StatusNotFound)
}

// Deletar tarefa
func DeleteTask(w http.ResponseWriter, r *http.Request) {
	setCORSHeaders(w)

	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Tarefa não encontrada", http.StatusNotFound)
}
