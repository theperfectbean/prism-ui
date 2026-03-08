<div class="skeleton">
	<div class="line w100"></div>
	<div class="line w80"></div>
	<div class="line w60"></div>
</div>

<style>
	.skeleton {
		display: grid;
		gap: 8px;
		padding: 10px 12px;
	}

	.line {
		height: 10px;
		border-radius: 999px;
		background: color-mix(in oklab, var(--text-secondary) 22%, transparent);
		animation: pulse 1.4s ease-in-out infinite;
	}

	.w100 {
		width: 100%;
	}

	.w80 {
		width: 80%;
		animation-delay: 0.12s;
	}

	.w60 {
		width: 60%;
		animation-delay: 0.24s;
	}

	@keyframes pulse {
		0%,
		100% {
			opacity: 0.45;
		}
		50% {
			opacity: 1;
		}
	}
</style>
