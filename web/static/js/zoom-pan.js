import { state } from './state.js';
import { scheduleRender } from './canvas.js';
import { pan, zoomAtPoint } from './viewport.js';

const WHEEL_ZOOM_FACTOR = 1.1;
const BUTTON_ZOOM_FACTOR = 1.1;
const DOUBLE_CLICK_ZOOM_FACTOR = 2;
const KEY_PAN_FRACTION = 0.1;
const DRAG_THRESHOLD_PX = 3;
const INTERACTION_DEBOUNCE_MS = 24;

const DEFAULT_VIEWPORT = { centerX: -0.5, centerY: 0, zoom: 1 };

let canvas = null;
let pointerStart = null;
let lastPointer = null;
let dragging = false;

function canvasSize() {
	const rect = canvas.getBoundingClientRect();

	return { rect, width: rect.width, height: rect.height };
}

// Um container ainda sem tamanho (janela minimizada, painel recolhido) faria a
// conversao dividir por zero e gravar NaN no estado, que o backend receberia como 0.
function applyViewport(viewport) {
	if (!Number.isFinite(viewport.centerX) || !Number.isFinite(viewport.centerY) || !Number.isFinite(viewport.zoom)) {
		return;
	}

	state.viewport.centerX = viewport.centerX;
	state.viewport.centerY = viewport.centerY;
	state.viewport.zoom = viewport.zoom;

	scheduleRender(INTERACTION_DEBOUNCE_MS);
}

function zoomAt(factor, clientX, clientY) {
	const { rect, width, height } = canvasSize();

	applyViewport(zoomAtPoint(state.viewport, factor, clientX - rect.left, clientY - rect.top, width, height));
}

function zoomAtCenter(factor) {
	const { width, height } = canvasSize();

	applyViewport(zoomAtPoint(state.viewport, factor, width / 2, height / 2, width, height));
}

function onWheel(event) {
	event.preventDefault();

	zoomAt(event.deltaY < 0 ? WHEEL_ZOOM_FACTOR : 1 / WHEEL_ZOOM_FACTOR, event.clientX, event.clientY);
}

function onDoubleClick(event) {
	event.preventDefault();

	zoomAt(DOUBLE_CLICK_ZOOM_FACTOR, event.clientX, event.clientY);
}

function onMouseDown(event) {
	pointerStart = { x: event.clientX, y: event.clientY };
	lastPointer = { ...pointerStart };
	dragging = false;
}

function onMouseMove(event) {
	if (!pointerStart) {
		return;
	}

	if (!dragging) {
		const distance = Math.hypot(event.clientX - pointerStart.x, event.clientY - pointerStart.y);
		if (distance < DRAG_THRESHOLD_PX) {
			return;
		}
		dragging = true;
	}

	const { width, height } = canvasSize();
	const dx = event.clientX - lastPointer.x;
	const dy = event.clientY - lastPointer.y;
	lastPointer = { x: event.clientX, y: event.clientY };

	applyViewport(pan(state.viewport, dx, dy, width, height));
}

function endDrag() {
	pointerStart = null;
	lastPointer = null;
	dragging = false;
}

function isFormControl(target) {
	return target instanceof HTMLInputElement || target instanceof HTMLSelectElement || target instanceof HTMLTextAreaElement;
}

function onKeyDown(event) {
	if (isFormControl(event.target)) {
		return;
	}

	const { width, height } = canvasSize();
	const stepX = width * KEY_PAN_FRACTION;
	const stepY = height * KEY_PAN_FRACTION;

	const steps = {
		w: [0, stepY],
		a: [stepX, 0],
		s: [0, -stepY],
		d: [-stepX, 0],
	};

	const step = steps[event.key.toLowerCase()];
	if (!step) {
		return;
	}

	event.preventDefault();
	applyViewport(pan(state.viewport, step[0], step[1], width, height));
}

function onReset() {
	applyViewport(DEFAULT_VIEWPORT);
}

export function init() {
	canvas = document.getElementById('fractal');

	canvas.addEventListener('wheel', onWheel, { passive: false });
	canvas.addEventListener('dblclick', onDoubleClick);
	canvas.addEventListener('mousedown', onMouseDown);
	window.addEventListener('mousemove', onMouseMove);
	window.addEventListener('mouseup', endDrag);
	window.addEventListener('keydown', onKeyDown);

	document.getElementById('zoom-in').addEventListener('click', () => zoomAtCenter(BUTTON_ZOOM_FACTOR));
	document.getElementById('zoom-out').addEventListener('click', () => zoomAtCenter(1 / BUTTON_ZOOM_FACTOR));
	document.getElementById('reset').addEventListener('click', onReset);
}
