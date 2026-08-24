const BASE_SPAN = 3.5;
const MIN_ZOOM = 1;
const MAX_ZOOM = 1e12;

function clampZoom(zoom) {
	return Math.min(Math.max(zoom, MIN_ZOOM), MAX_ZOOM);
}

// Espelha internal/viewport/viewport.go: qualquer divergencia aqui faz o ponto
// sob o cursor deixar de coincidir com o pixel que o backend renderizou.
export function spans(width, height, zoom) {
	const realSpan = BASE_SPAN / clampZoom(zoom);

	if (width <= 0 || height <= 0) {
		return { realSpan, imagSpan: realSpan };
	}

	return { realSpan, imagSpan: (realSpan * height) / width };
}

export function pixelToComplex(viewport, px, py, width, height) {
	const { realSpan, imagSpan } = spans(width, height, viewport.zoom);

	return {
		cReal: viewport.centerX + ((px - width / 2) * realSpan) / width,
		cImag: viewport.centerY + ((py - height / 2) * imagSpan) / height,
	};
}

export function zoomAtPoint(viewport, factor, px, py, width, height) {
	const { cReal, cImag } = pixelToComplex(viewport, px, py, width, height);
	const zoom = clampZoom(viewport.zoom * factor);
	const { realSpan, imagSpan } = spans(width, height, zoom);

	return {
		centerX: cReal - ((px - width / 2) * realSpan) / width,
		centerY: cImag - ((py - height / 2) * imagSpan) / height,
		zoom,
	};
}

export function pan(viewport, dxPx, dyPx, width, height) {
	const { realSpan, imagSpan } = spans(width, height, viewport.zoom);

	return {
		centerX: viewport.centerX - (dxPx * realSpan) / width,
		centerY: viewport.centerY - (dyPx * imagSpan) / height,
		zoom: viewport.zoom,
	};
}
