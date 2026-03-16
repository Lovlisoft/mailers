import { reactive } from "vue";

export const ui = reactive({
	openModals: {},
	sheetOpen: false,
});

export function openModal(id) {
	ui.openModals[id] = true;
}

export function closeModal(id) {
	ui.openModals[id] = false;
}

export function toggleModal(id) {
	ui.openModals[id] = !ui.openModals[id];
}

export function isModalOpen(id) {
	return !!ui.openModals[id];
}

export function showSheet() {
	ui.sheetOpen = true;
}

export function hideSheet() {
	ui.sheetOpen = false;
}

export function toggleSheet() {
	ui.sheetOpen = !ui.sheetOpen;
}
