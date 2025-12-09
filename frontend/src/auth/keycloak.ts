// authMiddleware.ts
import axios, { AxiosHeaders, type InternalAxiosRequestConfig } from "axios";
import Keycloak from "keycloak-js";

export const keycloak = new Keycloak({
  url: "http://localhost:8082/",
  realm: "todoapp",
  clientId: "todo-webapp",
});

export async function initAuth(): Promise<boolean> {
  const authenticated = await keycloak.init({
    onLoad: "check-sso",
    pkceMethod: "S256",
    checkLoginIframe: false,
    silentCheckSsoRedirectUri: `${window.location.origin}/silent-check-sso.html`,
  });

  if (!authenticated) {
    console.warn("User not authenticated! Attempting to force login.");
    keycloak.login();
    return false;
  }

  setupAxiosTokenInterceptor();

  return true;
}

function setupAxiosTokenInterceptor() {
  axios.interceptors.request.use(
    async (config: InternalAxiosRequestConfig) => {
      if (keycloak.token) {
        try {
          await keycloak.updateToken(30);
        } catch (e) {
          console.error("Token refresh failed", e);
          keycloak.login();
        }

        const token = `Bearer ${keycloak.token}`;

        if (!(config.headers instanceof AxiosHeaders)) {
          config.headers = new AxiosHeaders(config.headers);
        }

        config.headers.set("Authorization", token);
      }

      return config;
    }
  );
}

export default setupAxiosTokenInterceptor;

export async function getToken(): Promise<string | undefined> {
  if (keycloak.token) {
    await keycloak.updateToken(30);
  }
  return keycloak.token;
}
