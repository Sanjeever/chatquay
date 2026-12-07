fn main() {
    #[cfg(windows)]
    if std::env::var_os("CARGO_FEATURE_DESKTOP").is_some() {
        println!("cargo:rerun-if-changed=assets/chatquay.rc");
        println!("cargo:rerun-if-changed=assets/chatquay.ico");
        embed_resource::compile_for("assets/chatquay.rc", ["chatquay"], embed_resource::NONE)
            .manifest_optional()
            .expect("compile ChatQuay icon with the Windows SDK");
    }
}
