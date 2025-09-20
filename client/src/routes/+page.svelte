<script lang="ts">
	import { onMount } from 'svelte';

	let count = 0;
	let busy = false;

	async function inc() {
		busy = true;
		try {
			const res = await fetch('/api/counter', { method: 'POST' });
			const data = await res.json();
			if (data.value) count = data.value;
		} catch (e) {
			console.log(e);
		}
		busy = false;
	}

	async function load() {
		const res = await fetch('/api/counter');
		const data = await res.json();
		if (data.value) count = data.value;
	}

	onMount(load);
</script>

<div class="app">
	<div class="counter">{count}</div>
	<button on:click={inc} disabled={busy} class="btn">+</button>
</div>

<style>
	.app {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		min-height: 100vh;
		font-family: monospace;
		gap: 2rem;
	}

	.counter {
		font-size: 4rem;
		color: #000;
	}

	.btn {
		width: 80px;
		height: 80px;
		border: 1px solid #000;
		background: #fff;
		color: #000;
		font-size: 2rem;
		cursor: pointer;
	}

	.btn:disabled {
		background: #ccc;
		cursor: not-allowed;
	}

	:global(body) {
		margin: 0;
		padding: 0;
		background: #fff;
	}
</style>
