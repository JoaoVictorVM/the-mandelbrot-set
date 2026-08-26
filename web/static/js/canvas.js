import { state } from './state.js';
import { requestRender, RenderError, SUPERSEDED_STATUS } from './api.js';

const MIN_WIDTH = 100;
const MAX_WIDTH = 3840;
const MIN_HEIGHT = 100;
const MAX_HEIGHT = 2160;
const LOADING_DELAY_MS = 500;
const RESIZE_DEBOUNCE_MS = 150;

export const RENDER_COMPLETE_EVENT = 'render:complete';

let canvas = null;
let context = null;
let loadingIndicator = null;
let loadingTimer = null;
let renderTimer = null;
let latestRenderToken = 0;

function clamp(value, min, max) {
	return Math.min(Math.max(value, min), max);
}

// Mede o container, nao o canvas: o canvas recebe largura/altura em CSS px a cada
// render, e medi-lo de volta congelaria a resolucao no tamanho do render anterior.
function targetResolution() {
	const ratio = window.devicePixelRatio || 1;
	const rect = canvas.parentElement.getBoundingClientRect();

	return {
		cssWidth: rect.width,
		cssHeight: rect.height,
		width: clamp(Math.round(rect.width * ratio), MIN_WIDTH, MAX_WIDTH),
		height: clamp(Math.round(rect.height * ratio), MIN_HEIGHT, MAX_HEIGHT),
	};
}

function showLoadingAfterDelay() {
	loadingTimer = window.setTimeout(() => {
		loadingIndicator.hidden = false;
	}, LOADING_DELAY_MS);
}

function hideLoading() {
	window.clearTimeout(loadingTimer);
	loadingTimer = null;
	loadingIndicator.hidden = true;
}

function paint(pixels, width, height) {
	canvas.width = width;
	canvas.height = height;
	context.putImageData(new ImageData(new Uint8ClampedArray(pixels), width, height), 0, 0);
}

export async function render() {
	const { width, height, cssWidth, cssHeight } = targetResolution();

	canvas.style.width = `${cssWidth}px`;
	canvas.style.height = `${cssHeight}px`;

	latestRenderToken += 1;
	const token = latestRenderToken;

	showLoadingAfterDelay();

	try {
		const result = await requestRender(state, width, height);

		if (token !== latestRenderToken) {
			return;
		}

		paint(result.pixels, width, height);
		state.lastRenderDurationMs = result.durationMs;
		state.lastResolution = result.resolution;
		hideLoading();
		window.dispatchEvent(new CustomEvent(RENDER_COMPLETE_EVENT));
	} catch (error) {
		// Um render superado ja tem outro no lugar cuidando do indicador;
		// nos demais erros o indicador permanece visivel, pois nao ha UI de erro no MVP.
		if (error instanceof RenderError && error.status === SUPERSEDED_STATUS) {
			return;
		}

		console.error(error);
	}
}

export function scheduleRender(debounceMs) {
	window.clearTimeout(renderTimer);
	renderTimer = window.setTimeout(render, debounceMs);
}

function onResize() {
	scheduleRender(RESIZE_DEBOUNCE_MS);
}

export function init() {
	canvas = document.getElementById('fractal');
	loadingIndicator = document.getElementById('loading');
	context = canvas.getContext('2d');

	window.addEventListener('resize', onResize);

	render();
}
