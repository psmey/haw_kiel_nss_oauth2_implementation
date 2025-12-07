import Card from "@mui/joy/Card";
import "./UserInterface.css"
import { TodoItem } from "../components/TodoItem";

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
            <TodoItem label="test"></TodoItem>
          </Card>
        </div>
      </div >
    </>
  );
}
