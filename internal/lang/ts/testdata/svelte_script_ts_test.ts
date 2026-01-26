import { onMount } from "svelte";
import { APP_TITLE, EDITOR_PADDING } from "$lib/editor/editor_config";
import { formatAppTitleFromGlobal } from "$lib/editor/editor_build_info";
import openFile, { openFile as openFileIpc } from "../lib/editor/editor_controller";

const appTitle = formatAppTitleFromGlobal(APP_TITLE);
let editorScroll: HTMLElement | null = null;
const editorBundle = createPageEditor();
$: projectState = $projectsStore.state;
const setProjectPanelMode = (value: "add" | null) => {
};
function setupPageLifecycle() {
}
