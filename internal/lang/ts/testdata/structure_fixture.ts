import type { EditorPosition, EditorSelection } from "./editor_renderer";

export function comparePosition(a: EditorPosition, b: EditorPosition): number {
  if (a.line !== b.line) {
    return a.line - b.line;
  }
  return a.col_utf16 - b.col_utf16;
}

export function normalizeSelection(selection: EditorSelection) {
  const order = comparePosition(selection.anchor, selection.focus);
  if (order <= 0) {
    return {
      start: selection.anchor,
      end: selection.focus,
      isEmpty: order === 0,
    };
  }
  return {
    start: selection.focus,
    end: selection.anchor,
    isEmpty: false,
  };
}

export function lineUtf16Length(text: string): number {
  let length = 0;
  for (const ch of text) {
    length += ch.length;
  }
  return length;
}

export function clampColUtf16(text: string, col_utf16: number): number {
  return Math.max(0, Math.min(col_utf16, lineUtf16Length(text)));
}
