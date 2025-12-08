import Card from "@mui/joy/Card";
import "./UserInterface.css"
import { TodoList } from "../components/TodoList";

export function UserInterface() {
  return (
    <>
      <div className="app-container">
        <div className="content-container">
          <Card
            style={{
              display: 'flex',
              width: '100%'
            }}
          >
            <h2 style={{ marginTop: '0' }}>📋 <b>ToDo App</b></h2>
            <TodoList></TodoList>
          </Card>
        </div>
      </div >
    </>
  );
}
