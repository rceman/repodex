use serde::Serialize;
use std::io::{self, Read};
use tree_sitter::{Node, Parser};

#[derive(Serialize, Clone, Copy)]
struct Span {
    start: usize,
    end: usize,
}

#[derive(Serialize)]
struct Attr {
    name: String,
    value: String,
    value_span: Span,
}

#[derive(Serialize)]
struct Element {
    name: String,
    span: Span,
    attrs: Vec<Attr>,
    events: Vec<()>,
    close_span: Span,
    self_close: bool,
    start_tag: Span,
}

#[derive(Serialize)]
struct Output {
    elements: Vec<Element>,
}

fn main() -> Result<(), String> {
    let mut src = String::new();
    io::stdin()
        .read_to_string(&mut src)
        .map_err(|e| format!("read stdin: {e}"))?;

    let mut parser = Parser::new();
    let language: tree_sitter::Language = tree_sitter_svelte_ng::LANGUAGE.into();
    parser
        .set_language(&language)
        .map_err(|e| format!("set language: {e}"))?;

    let tree = parser
        .parse(&src, None)
        .ok_or("tree-sitter parse failed")?;

    let root = tree.root_node();
    let mut elements = Vec::new();
    collect_elements(root, src.as_bytes(), &mut elements);

    let out = Output { elements };
    let json = serde_json::to_string(&out).map_err(|e| format!("json encode: {e}"))?;
    println!("{json}");
    Ok(())
}

fn collect_elements(node: Node, src: &[u8], out: &mut Vec<Element>) {
    if is_element_node(node.kind()) {
        if let Some(entry) = build_element(node, src) {
            out.push(entry);
        }
    }
    let mut cursor = node.walk();
    for child in node.named_children(&mut cursor) {
        collect_elements(child, src, out);
    }
}

fn is_element_node(kind: &str) -> bool {
    matches!(kind, "element" | "component" | "inline_component")
}

fn build_element(node: Node, src: &[u8]) -> Option<Element> {
    let mut cursor = node.walk();
    let mut start_tag: Option<Node> = None;
    let mut self_close = false;
    let mut end_tag: Option<Node> = None;
    for child in node.named_children(&mut cursor) {
        match child.kind() {
            "start_tag" => start_tag = Some(child),
            "self_closing_tag" => {
                start_tag = Some(child);
                self_close = true;
            }
            "end_tag" => end_tag = Some(child),
            _ => {}
        }
    }
    let start_tag = start_tag?;
    let start_span = span_from_node(start_tag);
    let tag_text = &src[start_span.start..start_span.end];
    let tag_name = read_tag_name(tag_text)?;

    let attrs = collect_attributes(start_tag, src);
    let close_span = if let Some(end_tag) = end_tag {
        span_from_node(end_tag)
    } else if self_close {
        start_span.clone()
    } else {
        Span {
            start: start_span.end,
            end: start_span.end,
        }
    };

    Some(Element {
        name: tag_name,
        span: span_from_node(node),
        attrs,
        events: Vec::new(),
        close_span,
        self_close,
        start_tag: start_span,
    })
}

fn read_tag_name(tag_text: &[u8]) -> Option<String> {
    let mut i = 0;
    while i < tag_text.len() && is_ws(tag_text[i]) {
        i += 1;
    }
    if i < tag_text.len() && tag_text[i] == b'<' {
        i += 1;
    }
    while i < tag_text.len() && is_ws(tag_text[i]) {
        i += 1;
    }
    let start = i;
    while i < tag_text.len() {
        let ch = tag_text[i];
        if is_tag_char(ch) {
            i += 1;
        } else {
            break;
        }
    }
    if i <= start {
        return None;
    }
    Some(String::from_utf8_lossy(&tag_text[start..i]).to_string())
}

fn collect_attributes(start_tag: Node, src: &[u8]) -> Vec<Attr> {
    let mut attrs = Vec::new();
    let mut cursor = start_tag.walk();
    for child in start_tag.named_children(&mut cursor) {
        if let Some(name_node) = find_descendant_by_kind(
            child,
            &["attribute_name", "directive_name", "event_name", "name"],
        ) {
            let name_text = slice_text(src, name_node);
            if name_text.trim().is_empty() {
                continue;
            }
            let mut value_text = String::new();
            let mut value_span = Span { start: 0, end: 0 };
            if let Some(value_node) =
                find_descendant_by_kind(child, &["attribute_value", "value", "expression"])
            {
                value_text = slice_text(src, value_node);
                value_span = span_from_node(value_node);
            }
            attrs.push(Attr {
                name: name_text,
                value: value_text,
                value_span,
            });
        }
    }
    attrs
}

fn find_descendant_by_kind<'a>(node: Node<'a>, kinds: &[&str]) -> Option<Node<'a>> {
    if kinds.contains(&node.kind()) {
        return Some(node);
    }
    let mut cursor = node.walk();
    for child in node.named_children(&mut cursor) {
        if let Some(found) = find_descendant_by_kind(child, kinds) {
            return Some(found);
        }
    }
    None
}

fn slice_text(src: &[u8], node: Node) -> String {
    let span = span_from_node(node);
    String::from_utf8_lossy(&src[span.start..span.end]).to_string()
}

fn span_from_node(node: Node) -> Span {
    Span {
        start: node.start_byte(),
        end: node.end_byte(),
    }
}

fn is_ws(b: u8) -> bool {
    matches!(b, b' ' | b'\t' | b'\n' | b'\r')
}

fn is_tag_char(b: u8) -> bool {
    matches!(b, b'a'..=b'z' | b'A'..=b'Z' | b'0'..=b'9' | b'_' | b':' | b'-')
}
