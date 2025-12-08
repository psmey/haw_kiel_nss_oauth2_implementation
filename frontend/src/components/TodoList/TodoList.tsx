import { useEffect, useState } from "react";
import { TasksApi, Configuration, type OutgoingTask, type IncomingTask } from "../../api"; // adjust path to your generated client
import { TodoItem } from "../TodoItem";

export function TodoList() {
  const [todos, setTodos] = useState<OutgoingTask[]>([]);
  const [loading, setLoading] = useState(true);

  const api = new TasksApi(
    new Configuration({ basePath: "http://localhost:8081/api/v1" })
  );

  useEffect(() => {
    api.getTasks()
      .then((res) => {
        setTodos(res.data);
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

  let mytesttodo: OutgoingTask = {
    id: "123",
    title: "my test todo",
    done: true
  }

  if (loading) {
    return (
      <>
        <p style={{
          color: "GrayText"
        }}>Loading tasks...</p>
        <TodoItem label={mytesttodo.title} checked={mytesttodo.done} onChange={() => toggleTodo(mytesttodo)}></TodoItem>
      </>
    )
  }

  if (todos.length == 0) {
    return (
      <>
        <p style={{
          color: "GrayText"
        }}>No tasks so far</p>
        <TodoItem label={mytesttodo.title} checked={mytesttodo.done} onChange={() => toggleTodo(mytesttodo)}></TodoItem>
      </>
    )
  }

  return (
    <>
      <ul>
        {todos.map((todo) => (
          <li key={todo.id}>
            <TodoItem
              label={todo.title}
              checked={todo.done}
              onChange={() => toggleTodo(todo)}
            ></TodoItem>
          </li>
        ))}
        <li>
          <TodoItem label={mytesttodo.title} checked={mytesttodo.done} onChange={() => toggleTodo(mytesttodo)}></TodoItem>
        </li>
      </ul>
    </>
  );
}
