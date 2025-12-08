import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App.tsx'
import { initAuth } from './auth/keycloak.ts';


async function bootstrap() {
  const ok = await initAuth();
  if (!ok) {
    console.error("Keycloak failed to initialize");
    return;
  }

  createRoot(document.getElementById('root')!).render(
    <StrictMode>
      <App />
    </StrictMode>,
  )

}

bootstrap();
