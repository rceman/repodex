#[no_mangle]
pub extern "C" fn tree_sitter_svelte_language() -> *const ::std::ffi::c_void {
    let func = tree_sitter_svelte_ng::LANGUAGE.into_raw();
    unsafe { func() as *const ::std::ffi::c_void }
}
