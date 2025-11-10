export default function TaskCard({ task, onMove, onDelete }) {
  const statuses = ["todo", "doing", "done"];
  const currentIndex = statuses.indexOf(task.status);

  return (
    <div className="task-card">
      <h3>{task.title}</h3>
      <p>{task.description}</p>

      <div className="actions">
        {currentIndex > 0 && (
          <button onClick={() => onMove(task, statuses[currentIndex - 1])}>
            ←
          </button>
        )}
        {currentIndex < statuses.length - 1 && (
          <button onClick={() => onMove(task, statuses[currentIndex + 1])}>
            →
          </button>
        )}
        <button className="delete" onClick={() => onDelete(task.id)}>
          ✖
        </button>
      </div>
    </div>
  );
}
