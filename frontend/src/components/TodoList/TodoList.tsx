import { useEffect, useState } from "react";
import { TasksApi, Configuration, type OutgoingTask, type IncomingTask } from "../../api"; // adjust path to your generated client
import { TodoItem } from "../TodoItem";
import { AddTodoItem } from "../AddTodoItem";

export function TodoList() {
  const [todos, setTodos] = useState<OutgoingTask[]>([]);
  const [loading, setLoading] = useState(true);

  const api = new TasksApi(
    new Configuration({ basePath: "http://localhost:8081/api/v1" })
  );

  useEffect(() => {
    api.getTasks()
      .then((response) => {
        setTodos(response.data);
        setLoading(false);
      })
      .catch((err) => {
        console.error("Failed to fetch todos:", err);
        setLoading(false);
      });
  }, []);

  const toggleTodo = async (todo: OutgoingTask) => {
    const updatedTask: IncomingTask = {
      title: todo.title,
      done: !todo.done,
    };

    try {
      const res = await api.putTask(todo.id, updatedTask);

      setTodos((prev) =>
        prev.map((t) => (t.id === todo.id ? res.data : t))
      );
    } catch (err) {
      console.error("Failed to update todo:", err);
    }
  };

  const handleTaskAdded = (newTask: OutgoingTask) => {
    setTodos((prevTodos) => [newTask, ...prevTodos]);
  };

  if (loading) {
    return (
      <>
        <p style={{
          color: "GrayText"
        }}>Loading tasks...</p>
      </>
    )
  }

  if (todos.length == 0) {
    return (
      <>
        <p style={{
          color: "GrayText"
        }}>No tasks so far</p>
      </>
    )
  }

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
      <AddTodoItem onTaskAdded={handleTaskAdded} />
      {todos.map((todo) => {
        return (
          <TodoItem
            key={todo.id}
            label={todo.title}
            checked={todo.done}
            onChange={() => toggleTodo(todo)}
          />

        )
      })}
    </div>
  );
}
