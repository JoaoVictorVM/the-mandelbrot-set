import { state } from './state.js';
import { scheduleRender } from './canvas.js';

const MIN_ITERATIONS = 1;
const MAX_ITERATIONS = 10000;
const ITERATIONS_DEBOUNCE_MS = 300;

let iterationsInput = null;
let paletteSelect = null;

function clampIterations(value) {
	return Math.min(Math.max(value, MIN_ITERATIONS), MAX_ITERATIONS);
}

function onIterationsInput() {
	const parsed = Number.parseInt(iterationsInput.value, 10);

	// Campo vazio ou nao numerico mantem o ultimo valor valido em vez de enviar lixo.
	if (!Number.isFinite(parsed)) {
		return;
	}

	state.iterations = clampIterations(parsed);
	scheduleRender(ITERATIONS_DEBOUNCE_MS);
}

function onIterationsChange() {
	iterationsInput.value = state.iterations;
}

function onPaletteChange() {
	state.palette = paletteSelect.value;
	scheduleRender(0);
}

export function init() {
	iterationsInput = document.getElementById('iterations');
	paletteSelect = document.getElementById('palette');

	iterationsInput.value = state.iterations;
	paletteSelect.value = state.palette;

	iterationsInput.addEventListener('input', onIterationsInput);
	iterationsInput.addEventListener('change', onIterationsChange);
	paletteSelect.addEventListener('change', onPaletteChange);
}
