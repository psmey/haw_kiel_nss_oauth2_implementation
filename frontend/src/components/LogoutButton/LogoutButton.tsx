import LockOpenIcon from '@mui/icons-material/LockOpen';
import { Button } from "@mui/joy";
import { keycloak } from "../../auth/keycloak";

export function LogoutButton() {
  return (
    <Button
      startDecorator={<LockOpenIcon />}
      onClick={() => { keycloak.logout() }}
      style={{
        maxWidth: "12rem",
        height: "2rem"

      }}
    >Logout</Button>
  )
}
