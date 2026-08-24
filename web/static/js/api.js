export const SUPERSEDED_STATUS = 499;

export class RenderError extends Error {
	constructor(status) {
		super(`render falhou com status ${status}`);
		this.status = status;
	}
}

export async function requestRender(state, width, height) {
	const response = await fetch('/api/render', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({
			centerX: state.viewport.centerX,
			centerY: state.viewport.centerY,
			zoom: state.viewport.zoom,
			width,
			height,
			iterations: state.iterations,
			palette: state.palette,
		}),
	});

	if (!response.ok) {
		throw new RenderError(response.status);
	}

	const pixels = await response.arrayBuffer();

	return {
		pixels,
		durationMs: Number(response.headers.get('X-Render-Time-Ms')),
		resolution: response.headers.get('X-Resolution'),
	};
}
