import { useEffect, useState } from "react";
import Column from "./Column";
import { getTasks, createTask, updateTask, deleteTask } from "./api";
import "./index.css";

export default function App() {
  const [tasks, setTasks] = useState([]);
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");

  const loadTasks = async () => {
    const data = await getTasks();
    setTasks(data);
  };

  useEffect(() => {
    loadTasks();
  }, []);

  const handleCreate = async () => {
    if (!title.trim()) return alert("Título é obrigatório!");
    await createTask({ title, description, status: "todo" });
    setTitle("");
    setDescription("");
    loadTasks();
  };

  const handleUpdateStatus = async (task, newStatus) => {
    await updateTask(task.id, { ...task, status: newStatus });
    loadTasks();
  };

  const handleDelete = async (id) => {
    await deleteTask(id);
    loadTasks();
  };

  const columns = ["todo", "doing", "done"];

  return (
    <div className="app">
      <h1>Kanban de Tarefas</h1>

      <div className="new-task">
        <input
          type="text"
          placeholder="Título"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
        />
        <input
          type="text"
          placeholder="Descrição"
          value={description}
          onChange={(e) => setDescription(e.target.value)}
        />
        <button onClick={handleCreate}>Adicionar</button>
      </div>

      <div className="board">
        {columns.map((col) => (
          <Column
            key={col}
            title={col.toUpperCase()}
            tasks={tasks.filter((t) => t.status === col)}
            onMove={handleUpdateStatus}
            onDelete={handleDelete}
          />
        ))}
      </div>
    </div>
  );
}
