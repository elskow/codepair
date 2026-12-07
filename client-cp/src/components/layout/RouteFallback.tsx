import { Link } from "@tanstack/react-router";
import { AlertTriangle, Compass } from "lucide-react";

interface RouteErrorProps {
	error: Error;
	reset?: () => void;
}

export function RouteError({ error, reset }: RouteErrorProps) {
	return (
		<main className="min-h-screen bg-[#161616] text-[#f4f4f4] flex items-center justify-center p-6">
			<section className="w-full max-w-[440px] border border-[#393939] bg-[#262626]">
				<header className="flex h-12 items-center border-b border-[#393939] px-4">
					<h1 className="text-sm font-normal">CodePair</h1>
				</header>
				<div className="flex flex-col items-center p-8 text-center">
					<span className="mb-6 inline-flex h-12 w-12 items-center justify-center rounded-full border border-[#fa4d56] bg-[#fa4d5610] text-[#fa4d56]">
						<AlertTriangle size={24} strokeWidth={1.5} />
					</span>
					<h2 className="text-lg font-light">Something went wrong</h2>
					<p className="mt-2 text-sm leading-5 text-[#8d8d8d]">
						{error.message || "The page could not be rendered."}
					</p>
					<div className="mt-8 flex w-full gap-2">
						{reset ? (
							<button
								type="button"
								onClick={reset}
								className="h-10 flex-1 bg-[#0f62fe] text-sm font-medium text-white transition-colors hover:bg-[#0353e9] focus:outline-none focus:ring-2 focus:ring-[#0f62fe] focus:ring-offset-2 focus:ring-offset-[#262626]"
							>
								Try again
							</button>
						) : null}
						<a
							href="/"
							className="h-10 flex-1 border border-[#525252] text-sm font-medium text-[#f4f4f4] transition-colors hover:bg-[#353535] focus:outline-none focus:ring-2 focus:ring-[#0f62fe] focus:ring-offset-2 focus:ring-offset-[#262626] inline-flex items-center justify-center"
						>
							Go to dashboard
						</a>
					</div>
				</div>
			</section>
		</main>
	);
}

export function RouteNotFound() {
	return (
		<main className="min-h-screen bg-[#161616] text-[#f4f4f4] flex items-center justify-center p-6">
			<section className="w-full max-w-[440px] border border-[#393939] bg-[#262626]">
				<header className="flex h-12 items-center border-b border-[#393939] px-4">
					<h1 className="text-sm font-normal">CodePair</h1>
				</header>
				<div className="flex flex-col items-center p-8 text-center">
					<span className="mb-6 inline-flex h-12 w-12 items-center justify-center rounded-full border border-[#8d8d8d] bg-[#8d8d8d10] text-[#8d8d8d]">
						<Compass size={24} strokeWidth={1.5} />
					</span>
					<h2 className="text-lg font-light">Page not found</h2>
					<p className="mt-2 text-sm leading-5 text-[#8d8d8d]">
						This address does not match a CodePair route.
					</p>
					<Link
						to="/"
						className="mt-8 inline-flex h-10 w-full items-center justify-center bg-[#0f62fe] text-sm font-medium text-white transition-colors hover:bg-[#0353e9] focus:outline-none focus:ring-2 focus:ring-[#0f62fe] focus:ring-offset-2 focus:ring-offset-[#262626]"
					>
						Go to dashboard
					</Link>
				</div>
			</section>
		</main>
	);
}
