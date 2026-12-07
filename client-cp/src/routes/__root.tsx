import { createRootRoute, Outlet, redirect } from "@tanstack/react-router";
import React, { Suspense } from "react";
import "../app.css";
import { RouteError, RouteNotFound } from "../components/layout/RouteFallback";

const TanStackRouterDevtools =
	process.env.NODE_ENV === "production"
		? () => null
		: React.lazy(() =>
				import("@tanstack/router-devtools").then((res) => ({
					default: res.TanStackRouterDevtools,
				})),
			);

export const Route = createRootRoute({
	component: () => (
		<>
			<Outlet />
			<Suspense>
				<TanStackRouterDevtools />
			</Suspense>
		</>
	),
	errorComponent: ({ error, reset }) => (
		<RouteError error={error} reset={reset} />
	),
	notFoundComponent: RouteNotFound,
	beforeLoad: ({ location }) => {
		// Redirect /logout to login page and clear token
		if (location.pathname === "/logout") {
			localStorage.removeItem("token");
			throw redirect({
				to: "/login",
			});
		}
	},
});
