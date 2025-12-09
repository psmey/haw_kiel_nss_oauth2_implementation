import Card from "@mui/joy/Card";
import "./UserInterface.css"
import { TodoList } from "../components/TodoList";
import { LogoutButton } from "../components/LogoutButton";

export function UserInterface() {
  return (
    <>
      <div className="app-container">
        <div className="content-container">
          <Card
            style={{
              display: 'flex',
              width: '100%',
              gap: '2rem'
            }}
          >
            <div style={{
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              width: '100%',
            }}>
              <h2 style={{
                marginTop: '0',
                marginBottom: '0'
              }}>📋 <b>ToDo App</b></h2>
              <LogoutButton></LogoutButton>
            </div>
            <TodoList></TodoList>
          </Card>
        </div>
      </div >
    </>
  );
}
