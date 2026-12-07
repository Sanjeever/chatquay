fn main() {
    if std::env::var_os("CARGO_FEATURE_DESKTOP").is_some() {
        #[cfg(windows)]
        {
            println!("cargo:rerun-if-changed=assets/chatquay.rc");
            println!("cargo:rerun-if-changed=assets/chatquay.ico");
            embed_resource::compile_for("assets/chatquay.rc", ["chatquay"], embed_resource::NONE)
                .manifest_optional()
                .expect("compile ChatQuay icon with the Windows SDK");
        }
    }
}
