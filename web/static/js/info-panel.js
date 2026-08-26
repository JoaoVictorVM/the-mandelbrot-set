import { state } from './state.js';
import { RENDER_COMPLETE_EVENT } from './canvas.js';

const EMPTY_VALUE = '\u2014';

const zoomFormatter = new Intl.NumberFormat('en-US', {
	minimumFractionDigits: 2,
	maximumFractionDigits: 2,
});

let elements = null;

function formatZoom(zoom) {
	return `${zoomFormatter.format(zoom)}x`;
}

function formatCoordinate(value) {
	return value.toFixed(6);
}

function formatPalette(name) {
	return name.charAt(0).toUpperCase() + name.slice(1);
}

function formatDuration(durationMs) {
	return Number.isFinite(durationMs) ? `${durationMs} ms` : EMPTY_VALUE;
}

function formatResolution(resolution) {
	if (!resolution) {
		return EMPTY_VALUE;
	}

	const [width, height] = resolution.split('x');

	return `${width} \u00d7 ${height}`;
}

function update() {
	elements.zoom.textContent = formatZoom(state.viewport.zoom);
	elements.centerX.textContent = formatCoordinate(state.viewport.centerX);
	elements.centerY.textContent = formatCoordinate(state.viewport.centerY);
	elements.iterations.textContent = String(state.iterations);
	elements.palette.textContent = formatPalette(state.palette);
	elements.renderTime.textContent = formatDuration(state.lastRenderDurationMs);
	elements.resolution.textContent = formatResolution(state.lastResolution);
}

export function init() {
	elements = {
		zoom: document.getElementById('info-zoom'),
		centerX: document.getElementById('info-x'),
		centerY: document.getElementById('info-y'),
		iterations: document.getElementById('info-iterations'),
		palette: document.getElementById('info-palette'),
		renderTime: document.getElementById('info-render-time'),
		resolution: document.getElementById('info-resolution'),
	};

	window.addEventListener(RENDER_COMPLETE_EVENT, update);
}
