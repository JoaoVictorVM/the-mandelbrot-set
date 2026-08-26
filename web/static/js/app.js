import { init as initCanvas } from './canvas.js';
import { init as initZoomPan } from './zoom-pan.js';
import { init as initControls } from './controls.js';
import { init as initInfoPanel } from './info-panel.js';

initInfoPanel();
initCanvas();
initZoomPan();
initControls();
