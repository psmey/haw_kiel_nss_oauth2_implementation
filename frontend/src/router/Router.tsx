import { createBrowserRouter, RouterProvider, type RouteObject } from 'react-router';
import { UserInterface } from '../UserInterface';

const routeObject: RouteObject[] = [
  {
    path: '/',
    Component: UserInterface,
  },
]

export function Router() {
  const router = createRouter();

  return <RouterProvider router={router}></RouterProvider>;
}

function createRouter() {
  return createBrowserRouter(routeObject);
}
