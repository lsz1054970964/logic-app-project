package handlers

import (
	"html/template"
	"net/http"
	"strconv"

	"logicquiz/serverside/models"
	"logicquiz/serverside/repository"
)

type AdminHandler struct {
	AdminRepo *repository.AdminRepository
}

type AdminPageData struct {
	Tasks       []models.Task
	Users       []struct {
		ID       int
		Username string
	}
	Easiest     *repository.TaskPerformanceRow
	Hardest     *repository.TaskPerformanceRow
	Page        int
	PageSize    int
	TotalTasks  int
	HasPrevPage bool
	HasNextPage bool
	PrevPage    int
	NextPage    int
}

func (h *AdminHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	page := 1
	pageSize := 20

	if raw := r.URL.Query().Get("page"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			page = parsed
		}
	}

	offset := (page - 1) * pageSize

	totalTasks, _ := h.AdminRepo.CountTasks()
	tasks, _ := h.AdminRepo.ListTasks(pageSize, offset)
	users, _ := h.AdminRepo.ListUsers()
	easiest, _ := h.AdminRepo.GetEasiestTask()
	hardest, _ := h.AdminRepo.GetHardestTask()

	hasPrev := page > 1
	hasNext := offset+pageSize < totalTasks

	data := AdminPageData{
		Tasks:       tasks,
		Users:       users,
		Easiest:     easiest,
		Hardest:     hardest,
		Page:        page,
		PageSize:    pageSize,
		TotalTasks:  totalTasks,
		HasPrevPage: hasPrev,
		HasNextPage: hasNext,
		PrevPage:    page - 1,
		NextPage:    page + 1,
	}

	tmpl := template.Must(template.New("admin").Parse(adminHTML))
	_ = tmpl.Execute(w, data)
}

func (h *AdminHandler) AddTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	task := models.Task{
		ID:            r.FormValue("id"),
		LogicType:     r.FormValue("logic_type"),
		TaskType:      r.FormValue("task_type"),
		Difficulty:    r.FormValue("difficulty"),
		QuestionText:  r.FormValue("question_text"),
		Formula:       r.FormValue("formula"),
		CorrectAnswer: r.FormValue("correct_answer"),
		Explanation:   r.FormValue("explanation"),
		Options:       []string{"True", "False"},
		Points:        2,
	}

	if task.LogicType == "propositional" {
		task.Points = 3
	}

	_ = h.AdminRepo.AddTask(task)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *AdminHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	taskID := r.FormValue("task_id")
	_ = h.AdminRepo.DeleteTask(taskID)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *AdminHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	userID, _ := strconv.Atoi(r.FormValue("user_id"))
	_ = h.AdminRepo.DeleteUser(userID)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *AdminHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	userID, _ := strconv.Atoi(r.FormValue("user_id"))
	newPassword := r.FormValue("new_password")

	if newPassword == "" {
		http.Error(w, "new password is required", http.StatusBadRequest)
		return
	}

	if err := h.AdminRepo.ResetPassword(userID, newPassword); err != nil {
		http.Error(w, "failed to reset password", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

const adminHTML = `
<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <title>Admin Dashboard</title>
  <style>
    body { font-family: Arial, sans-serif; margin: 24px; }
    h1, h2 { margin-top: 24px; }
    table { border-collapse: collapse; width: 100%; margin-top: 12px; }
    th, td { border: 1px solid #ccc; padding: 8px; text-align: left; vertical-align: top; }
    form.inline { display: inline; }
    .card { border: 1px solid #ccc; border-radius: 8px; padding: 16px; margin-bottom: 20px; }
    input, textarea, select, button { margin: 6px 0; padding: 8px; }
    textarea { width: 100%; min-height: 70px; }
    .pager { margin-top: 12px; display: flex; gap: 12px; align-items: center; }
    .reset-form { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
  </style>
</head>
<body>
  <h1>Admin Dashboard</h1>

  <div class="card">
    <h2>Tasks</h2>
    <form method="post" action="/admin/tasks/add">
      <div><input name="id" placeholder="Task ID" required></div>
      <div>
        <select name="logic_type">
          <option value="propositional">propositional</option>
          <option value="fol">fol</option>
        </select>
      </div>
      <div>
        <select name="task_type">
          <option value="truth_evaluation">truth_evaluation</option>
          <option value="equivalence">equivalence</option>
          <option value="model_checking">model_checking</option>
        </select>
      </div>
      <div>
        <select name="difficulty">
          <option value="easy">easy</option>
          <option value="medium">medium</option>
          <option value="hard">hard</option>
        </select>
      </div>
      <div><input name="formula" placeholder="Formula"></div>
      <div><input name="correct_answer" placeholder="Correct Answer" required></div>
      <div><textarea name="question_text" placeholder="Question text" required></textarea></div>
      <div><textarea name="explanation" placeholder="Explanation" required></textarea></div>
      <button type="submit">Add New Task</button>
    </form>

    <table>
      <tr>
        <th>Task ID</th>
        <th>Formula</th>
        <th>Category</th>
        <th>Actions</th>
      </tr>
      {{range .Tasks}}
      <tr>
        <td>{{.ID}}</td>
        <td>{{if .Formula}}{{.Formula}}{{else}}{{.FormulaLeft}} / {{.FormulaRight}}{{end}}</td>
        <td>{{.LogicType}}</td>
        <td>
          <form class="inline" method="post" action="/admin/tasks/delete">
            <input type="hidden" name="task_id" value="{{.ID}}">
            <button type="submit">Delete</button>
          </form>
        </td>
      </tr>
      {{end}}
    </table>

    <div class="pager">
      <span>Page {{.Page}}</span>
      {{if .HasPrevPage}}
        <a href="/admin?page={{.PrevPage}}"><button type="button">Previous</button></a>
      {{end}}
      {{if .HasNextPage}}
        <a href="/admin?page={{.NextPage}}"><button type="button">Next</button></a>
      {{end}}
      <span>Total Tasks: {{.TotalTasks}}</span>
    </div>
  </div>

  <div class="card">
    <h2>User Management</h2>
    <table>
      <tr>
        <th>User ID</th>
        <th>Username</th>
        <th>Actions</th>
      </tr>
      {{range .Users}}
      <tr>
        <td>{{.ID}}</td>
        <td>{{.Username}}</td>
        <td>
          <form class="reset-form" method="post" action="/admin/users/reset-password">
            <input type="hidden" name="user_id" value="{{.ID}}">
            <input type="text" name="new_password" placeholder="New password" required>
            <button type="submit">Reset Password</button>
          </form>
          <form class="inline" method="post" action="/admin/users/delete">
            <input type="hidden" name="user_id" value="{{.ID}}">
            <button type="submit">Delete</button>
          </form>
        </td>
      </tr>
      {{end}}
    </table>
  </div>

  <div class="card">
    <h2>Task Performance Overview</h2>
    <p>
      Easiest Task:
      {{if .Easiest}}{{.Easiest.TaskID}} ({{printf "%.1f" .Easiest.CorrectRate}} correct rate, {{.Easiest.AttemptCount}} attempts){{else}}No data{{end}}
    </p>
    <p>
      Hardest Task:
      {{if .Hardest}}{{.Hardest.TaskID}} ({{printf "%.1f" .Hardest.CorrectRate}} correct rate, {{.Hardest.AttemptCount}} attempts){{else}}No data{{end}}
    </p>
  </div>
</body>
</html>
`