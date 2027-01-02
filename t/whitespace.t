use t;

my $tutorial = from-toml('config/data/langs.toml'.IO)<Whitespace><example>;

for post-solution(:hole<tutorial>, :lang<whitespace>, :code($tutorial))<runs>.list -> $run {
    ok $run<pass>, 'Tutorial passes';
    is $run<stderr>, '', 'Tutorial has no stderr';
}

# A Whitespace program for fibonacci; S/T/L are expanded to literal instruction bytes.
my $code = ws(q:to/WS/);
    SSSLSSSLTTSSSSTLSSSTLTTSSSSTSLSSSTTTTTLTTSLSSSLSSSLTTTTLSTSSSTSTSLTLSSSS
    SLTTTSSSTLTTTTSSSSSSLSSSTLTTTTTSSSSTLSLTTTSSSSTSLTTTSSSTLTSSTSLSSSSTSLSL
    TTTSLTSTLLSLSLLSSTLLLL
    WS
for post-solution(:hole<fibonacci>, :lang<whitespace>, :$code)<runs>.list -> $run {
    ok $run<pass>, 'fibonacci passes';
    is $run<stderr>, '', 'fibonacci has no stderr';
}

# A Whitespace program for rot13; S/T/L are expanded to literal instruction bytes.
$code = ws(q:to/WS/);
    LSSSLSSSLTLTSSSSLTTTSLSLTTTTLSLSLTSSTLSLSSSSTSSSSSTLTSSTLTTTSLSLSSSSTSTT
    STTLTSSTLTTSSLSLSSSSTTSSSSTLTSSTLTTTSLSLSSSSTTTTSTTLTSSTLTTSTTLLSLTSLLSS
    SSLSSSTSSSSSTLTSSTSSSTTSTLTSSSSSSTTSTSLTSTTSSSTSSSSSTLTSSSLSLTSLLSSSTTLS
    SSTTSSSSTLTSSTSSSTTSTLTSSSSSSTTSTSLTSTTSSSTTSSSSTLTSSSLSSTSLTLSSLSLSLLSS
    STLSLLSSSTSTSLTLSSLSLSLLSSTTLSLLLLL
    WS
for post-solution(:hole<rot13>, :lang<whitespace>, :$code)<runs>.list -> $run {
    ok $run<pass>, 'rot13 passes';
    is $run<stderr>, '', 'rot13 has no stderr';
}

# A Whitespace program for gray-code-encoder; S/T/L are expanded to literal instruction bytes.
$code = ws(q:to/WS/);
    SSSLSSSTTTTTSTSSSSLTTSLSSSLSSSTLTLTTSSSTLTTTSSTTLSLTLSSTLSLSSSSTSLTSTTST
    SSTLSSSTSLTSTSSLSSSSTSLTSTTSTSSTSLTSSSSSSTSLTSTTSLTSSSTSLSLTTTSSTLSTSLSS
    STSLTTTSLSLTSSSLLSLTLLSSSSLSLLLSSSTLSLSLTTTSLTLSTLSLSTLLSSTSLSLLSSSTSTSL
    TLSSSSSLTTTSSSTLTSSTSLSSSSLSLTTTSLTSTTLLSLSLLSSTTLLLL
    WS
for post-solution(:hole<gray-code-encoder>, :lang<whitespace>, :$code)<runs>.list -> $run {
    ok $run<pass>, 'gray-code-encoder passes';
    is $run<stderr>, '', 'gray-code-encoder has no stderr';
}

# A Whitespace program for quine; S/T/L are expanded to literal instruction bytes.
$code = ws(q:to/WS/);
    SSSTTSSSSSSTSSSTSSTSTSTSSSSSSSSSTSSSSSSSSSSTSSTTSSSSSSSSSSSSTSSSSSSSSSST
    SSTTSSSSSSSSSSSSTSSSSSSSSSSTSSTTSSSSSSSSSSTSTTSSSSSSSTSSTSTSTTSSSSSSSTSS
    STSSSSSSSSSSTSSTSSTSSSTSTSSTSSTSSSSSSSTSSTSSTSSSTSSSSTSSSTSSTSSSTTSTSSST
    SSSTSTSSSSSSTTSSSTSTSTSSSSSSSSSTSSSTSSSTSSTSTSSSTTSSSSSSTSTSSSTSTSTTSSTS
    SSSTSSSSSSSSTSSSSSSSSSSTSSTSSSSSSSTTSSSSSTSSSTSSSSSTSTSSSSSSSSTTSSSTSTSS
    SSSSSSTSSSTSSTSSTTSSSSSSSSSSTSTTSSSSSSSTSSTSTSTTSSSSSSTSSTSSSTSSSSSSSSSS
    TSSSSTSSTSSSTSTSSTSSTSSSSSSSTSSSSTSSTSSSTSSSSTSSSTSSTSSSTSTTSTSSSTSSTSST
    STSSSSSSTSTTSSSTSTSSSTSTSTSSSSSSSSSSSTSSSTSSSTSSTSTSSSSSTTSSSTSSSSSSSSSS
    TSTSSSSTSSTSSSSTSSSSSSSSTSSSSSSSTSTTSSTSSSSSTSTSSSSTSSSSSSSSTSSSSSSSSSST
    SSTSSSSSSSTTSSSSSTSSSTSSSSSSSTSTSSSSSSSSSSTTSSSTSTSTSTSTSLSSSLSLTTTSSSST
    SSSSSLTLSSSSSTSSSSSLTLSSSSSTSSSSSLTLSSSSTTLSSSLTTTLSSSLSLSSSSTSLTSTTSLTS
    SSTSLTSTSSLSLTSTLLSLSLLSSTLSLLLSSSSLSLSLTTSTLSSTTSTTTLTSSLSSSTSSSSSLTSSS
    TLSSLSLSSLLSSSTLSLLSSSTSTSLTLSSSSTTLSSSLTTTLSSTSLSLSSSSTSSLTSTTSLTSSSTSS
    LTSTSSLSLTSTTLLSLTSLLSSTTLSLLSLLLSSSSSLSLSLTTSSTLSLSSSSTTSSLTSSLSSSTSSST
    TLTSSTTSSLSSSTSSSSSLTSSSTLSSLSLSSSLLSSSSTLSLLLLL
    WS
for post-solution(:hole<quine>, :lang<whitespace>, :$code)<runs>.list -> $run {
    ok $run<pass>, 'quine passes';
    is $run<stderr>, '', 'quine has no stderr';
}

# No source argument can select runtime flags, read a file or pass by printing nothing.
for '', '   ', "\n\n\n", '--version', '--help', '/etc/passwd' -> $invalid {
    my $run = post-solution(:hole<quine>, :lang<whitespace>, :code($invalid))<runs>[0];
    nok $run<pass>, 'Trivial Whitespace quine is rejected';
    is $run<stdout>, '', 'No implicit or command-line output';
}

done-testing;

sub ws($tokens) { $tokens.subst(/\s/, '', :g).trans('STL' => " \t\n") }
