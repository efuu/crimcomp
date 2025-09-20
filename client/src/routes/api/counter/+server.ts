import { json } from '@sveltejs/kit';

const baseUrl = 'http://localhost:8080';

async function callService(method: string) {
	const res = await fetch(`${baseUrl}/counter.v1.CounterService/${method}`, {
		method: 'POST',
		headers: {
			'Content-Type': 'application/json',
			'Connect-Protocol-Version': '1'
		},
		body: '{}'
	});
	
	if (!res.ok) throw new Error(`${res.status}`);
	
	const data = await res.json();
	return json({ value: Number(data.value) });
}

export async function POST() {
	try {
		return await callService('IncrementCounter');
	} catch (e) {
		return json({ error: 'failed' }, { status: 500 });
	}
}

export async function GET() {
	try {
		return await callService('GetCounter');
	} catch (e) {
		return json({ error: 'failed' }, { status: 500 });
	}
}
