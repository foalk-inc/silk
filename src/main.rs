//! Spike: the official Solid compiler behind a stdin/stdout CLI.
//!
//!   silk-solid once <filename>   source on stdin, JavaScript on stdout
//!   silk-solid serve             many files over one process
//!   silk-solid resolve           npm dependency resolution (see resolve.rs)
//!
//! serve framing: request  "<filename>\t<len>\n<source>"
//!                response "<ok|err>\t<len>\n<body>"

mod resolve;

use std::io::{self, BufRead, Read, Write};

use solidjs_compiler::{CompileOptions, TransformRefreshOptions, compile, transform_refresh};

fn transform(filename: &str, source: &str) -> Result<String, String> {
    let options = CompileOptions {
        filename: Some(filename.into()),
        dev: true,
        lower_show: false,
        ..CompileOptions::default()
    };
    let jsx = compile(source, &options).map_err(|e| e.to_string())?;
    let refreshed = transform_refresh(
        jsx.code,
        Some(TransformRefreshOptions {
            filename: Some(filename.into()),
            bundler: Some("vite".into()), // emits import.meta.hot
            import_source: Some("solid-js/refresh".into()),
            ..Default::default()
        }),
    )
    .map_err(|e| e.to_string())?;
    Ok(refreshed.code)
}

fn main() -> io::Result<()> {
    let args: Vec<String> = std::env::args().skip(1).collect();
    let args: Vec<&str> = args.iter().map(String::as_str).collect();
    let mut input = io::stdin().lock();
    let mut output = io::stdout().lock();

    match args.as_slice() {
        ["once", filename] => {
            let mut source = String::new();
            input.read_to_string(&mut source)?;
            match transform(filename, &source) {
                Ok(code) => output.write_all(code.as_bytes())?,
                Err(message) => {
                    eprintln!("{message}");
                    std::process::exit(1);
                }
            }
        }
        ["resolve"] => {
            let mut request = String::new();
            input.read_to_string(&mut request)?;
            let response = resolve::resolve(&request).map_err(io::Error::other)?;
            output.write_all(response.as_bytes())?;
        }
        ["serve"] => {
            let mut header = String::new();
            while input.read_line(&mut header)? > 0 {
                let (filename, len) = header
                    .trim_end()
                    .split_once('\t')
                    .and_then(|(f, l)| Some((f, l.parse::<usize>().ok()?)))
                    .ok_or_else(|| io::Error::other("bad request header"))?;
                let mut source = vec![0; len];
                input.read_exact(&mut source)?;
                let source = String::from_utf8(source).map_err(io::Error::other)?;
                let (status, body) = match transform(filename, &source) {
                    Ok(code) => ("ok", code),
                    Err(message) => ("err", message),
                };
                write!(output, "{status}\t{}\n{body}", body.len())?;
                output.flush()?;
                header.clear();
            }
        }
        _ => {
            eprintln!("usage: silk-solid once <filename> | serve | resolve");
            std::process::exit(2);
        }
    }
    Ok(())
}
