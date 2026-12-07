interface BrandMarkProps {
	size?: number;
}

export function BrandMark({ size = 20 }: BrandMarkProps) {
	return (
		<svg
			viewBox="0 0 64 64"
			width={size}
			height={size}
			role="img"
			aria-label="CodePair"
			focusable="false"
		>
			<rect width="64" height="64" rx="14" fill="#161616" />
			<path
				d="M25 19 14 32l11 13"
				fill="none"
				stroke="#f4f4f4"
				strokeWidth="5"
				strokeLinecap="round"
				strokeLinejoin="round"
			/>
			<path
				d="M39 19l11 13-11 13"
				fill="none"
				stroke="#0f62fe"
				strokeWidth="5"
				strokeLinecap="round"
				strokeLinejoin="round"
			/>
			<circle cx="32" cy="32" r="2.5" fill="#8d8d8d" />
		</svg>
	);
}
