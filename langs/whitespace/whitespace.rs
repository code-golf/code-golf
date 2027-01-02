use std::env;
use std::io::{self, BufRead, Read};
use std::process::ExitCode;

use lazy_wspace::vm::Vm;
use wspace_syntax::ws::{ast::Parser, lex::StdLexer};

// Keep character input unchanged. For number input, an argument terminator is
// also a line terminator, so readi can read a numeric argument directly.
struct ArgumentInput<R>(R);

impl<R: Read> Read for ArgumentInput<R> {
    fn read(&mut self, buf: &mut [u8]) -> io::Result<usize> {
        self.0.read(buf)
    }
}

impl<R: BufRead> BufRead for ArgumentInput<R> {
    fn fill_buf(&mut self) -> io::Result<&[u8]> {
        self.0.fill_buf()
    }

    fn consume(&mut self, amount: usize) {
        self.0.consume(amount);
    }

    fn read_line(&mut self, line: &mut String) -> io::Result<usize> {
        let mut bytes = Vec::new();
        loop {
            let buf = self.fill_buf()?;
            if buf.is_empty() {
                break;
            }
            let terminator = buf.iter().position(|&b| b == b'\n' || b == 0);
            let count = terminator.map_or(buf.len(), |i| i + 1);
            bytes.extend_from_slice(&buf[..count]);
            self.consume(count);
            if terminator.is_some() {
                *bytes.last_mut().unwrap() = b'\n';
                break;
            }
        }
        let text = std::str::from_utf8(&bytes)
            .map_err(|err| io::Error::new(io::ErrorKind::InvalidData, err))?;
        line.push_str(text);
        Ok(bytes.len())
    }
}

fn main() -> ExitCode {
    // The runner supplies exactly one argument, the literal source code.
    // In particular, no part of the submitted code is interpreted as a path,
    // command-line option, assembly program or other execution mode.
    let mut args = env::args_os().skip(1);
    let Some(source) = args.next() else {
        eprintln!("Expected a Whitespace program.");
        return ExitCode::FAILURE;
    };
    if args.next().is_some() {
        eprintln!("Expected exactly one source argument.");
        return ExitCode::FAILURE;
    }

    let lexer = StdLexer::from_utf8_lazy(source.as_encoded_bytes());
    let program = Parser::new(lexer).map(|(inst, _)| inst).collect();
    let mut stdout = io::stdout().lock();
    let stdin = ArgumentInput(io::stdin().lock());
    let mut vm = Vm::new(program, stdin, &mut stdout);
    match vm.execute() {
        Ok(()) => ExitCode::SUCCESS,
        Err(err) => {
            eprintln!("{err}");
            ExitCode::FAILURE
        }
    }
}
