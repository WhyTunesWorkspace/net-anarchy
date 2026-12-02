package strategy

// DefaultCatalog is the built-in list of winws strategies.
//
// Net Anarchy runs one winws process per service, so every strategy is scoped to
// that service's traffic. The structure follows the Flowseal Windows bundle, but
// Discord voice/STUN sections live only in the Discord-specific strategy to
// avoid two processes fighting over the same packets.
//
// Placeholders:
//
//	{BIN}      - directory containing winws.exe (fake TLS/QUIC files)
//	{HOSTLIST} - --hostlist=<generated per-service file>
func DefaultCatalog() []Strategy {
	return []Strategy{
		{
			ID:          "general",
			Name:        "General (multisplit + QUIC)",
			Description: "QUIC fake for UDP/443 and TCP multisplit with the 4pda pattern.",
			Args: []string{
				"--wf-tcp=80,443,2053,2083,2087,2096,8443",
				"--wf-udp=443",
				"--filter-udp=443", "{HOSTLIST}",
				"--dpi-desync=fake", "--dpi-desync-repeats=6",
				"--dpi-desync-fake-quic={BIN}/quic_initial_www_google_com.bin",
				"--new",
				"--filter-tcp=80,443,8443", "{HOSTLIST}",
				"--dpi-desync=multisplit", "--dpi-desync-split-seqovl=568",
				"--dpi-desync-split-pos=1",
				"--dpi-desync-split-seqovl-pattern={BIN}/tls_clienthello_4pda_to.bin",
			},
			Tags: []string{"tls", "quic", "split"},
		},
		{
			ID:          "general_alt",
			Name:        "General ALT (fake + fakedsplit)",
			Description: "QUIC fake plus fake TLS + fakedsplit with the STUN/Google patterns.",
			Args: []string{
				"--wf-tcp=80,443,2053,2083,2087,2096,8443",
				"--wf-udp=443",
				"--filter-udp=443", "{HOSTLIST}",
				"--dpi-desync=fake", "--dpi-desync-repeats=6",
				"--dpi-desync-fake-quic={BIN}/quic_initial_www_google_com.bin",
				"--new",
				"--filter-tcp=80,443,8443", "{HOSTLIST}",
				"--dpi-desync=fake,fakedsplit", "--dpi-desync-repeats=6",
				"--dpi-desync-fooling=ts", "--dpi-desync-fakedsplit-pattern=0x00",
				"--dpi-desync-fake-tls={BIN}/stun.bin",
				"--dpi-desync-fake-tls={BIN}/tls_clienthello_www_google_com.bin",
				"--dpi-desync-fake-http={BIN}/tls_clienthello_www_sferum_ru.bin",
			},
			Tags: []string{"tls", "quic", "fake", "split"},
		},
		{
			ID:          "general_simple",
			Name:        "General Simple (fake + split2)",
			Description: "QUIC fake plus fake TLS + split2.",
			Args: []string{
				"--wf-tcp=80,443,2053,2083,2087,2096,8443",
				"--wf-udp=443",
				"--filter-udp=443", "{HOSTLIST}",
				"--dpi-desync=fake", "--dpi-desync-repeats=6",
				"--dpi-desync-fake-quic={BIN}/quic_initial_www_google_com.bin",
				"--new",
				"--filter-tcp=80,443,8443", "{HOSTLIST}",
				"--dpi-desync=fake,split2", "--dpi-desync-repeats=2",
				"--dpi-desync-fooling=md5sig",
				"--dpi-desync-fake-tls={BIN}/stun.bin",
			},
			Tags: []string{"tls", "quic", "fake", "split"},
		},
		{
			ID:          "general_fake",
			Name:        "General Fake (disorder)",
			Description: "QUIC fake plus fake TLS + disorder2 with TTL fooling.",
			Args: []string{
				"--wf-tcp=80,443,2053,2083,2087,2096,8443",
				"--wf-udp=443",
				"--filter-udp=443", "{HOSTLIST}",
				"--dpi-desync=fake", "--dpi-desync-repeats=6",
				"--dpi-desync-fake-quic={BIN}/quic_initial_www_google_com.bin",
				"--new",
				"--filter-tcp=80,443,8443", "{HOSTLIST}",
				"--dpi-desync=fake,disorder2", "--dpi-desync-fooling=md5sig",
				"--dpi-desync-ttl=1",
				"--dpi-desync-fake-tls={BIN}/stun.bin",
			},
			Tags: []string{"tls", "quic", "fake"},
		},
		{
			ID:          "general_split",
			Name:        "General Split (syndata)",
			Description: "SYN data + multisplit, no fake files.",
			Args: []string{
				"--wf-tcp=80,443,2053,2083,2087,2096,8443",
				"--filter-tcp=80,443,8443", "{HOSTLIST}",
				"--dpi-desync=syndata,multisplit",
				"--dpi-desync-split-pos=1",
			},
			Tags: []string{"tls", "split", "syn"},
		},
		{
			ID:          "discord_voice",
			Name:        "Discord voice / STUN",
			Description: "Fake for Discord voice ports and STUN plus split for discord.media.",
			Args: []string{
				"--wf-tcp=80,443,2053,2083,2087,2096,8443",
				"--wf-udp=443,19294-19344,50000-50100",
				"--filter-udp=19294-19344,50000-50100", "--filter-l7=discord,stun",
				"--dpi-desync=fake", "--dpi-desync-repeats=6",
				"--dpi-desync-fake-discord={BIN}/ACTIVE_DISCORD_UDP.bin",
				"--dpi-desync-fake-stun={BIN}/ACTIVE_DISCORD_UDP.bin",
				"--new",
				"--filter-tcp=2053,2083,2087,2096,8443", "--hostlist-domains=discord.media",
				"--dpi-desync=multisplit", "--dpi-desync-split-seqovl=681",
				"--dpi-desync-split-pos=1",
				"--dpi-desync-split-seqovl-pattern={BIN}/tls_clienthello_www_google_com.bin",
				"--new",
				"--filter-tcp=80,443,8443", "{HOSTLIST}",
				"--dpi-desync=multisplit", "--dpi-desync-split-seqovl=568",
				"--dpi-desync-split-pos=1",
				"--dpi-desync-split-seqovl-pattern={BIN}/tls_clienthello_4pda_to.bin",
			},
			Tags: []string{"discord", "udp", "stun"},
			For:  []string{"discord"},
		},
		{
			ID:          "youtube_quic",
			Name:        "YouTube QUIC",
			Description: "QUIC fake for UDP/443 plus TCP multisplit with ip-id=zero for YouTube.",
			Args: []string{
				"--wf-tcp=80,443",
				"--wf-udp=443",
				"--filter-udp=443", "{HOSTLIST}",
				"--dpi-desync=fake", "--dpi-desync-repeats=6",
				"--dpi-desync-fake-quic={BIN}/quic_initial_www_google_com.bin",
				"--new",
				"--filter-tcp=80,443", "{HOSTLIST}", "--ip-id=zero",
				"--dpi-desync=multisplit", "--dpi-desync-split-seqovl=681",
				"--dpi-desync-split-pos=1",
				"--dpi-desync-split-seqovl-pattern={BIN}/tls_clienthello_www_google_com.bin",
			},
			Tags: []string{"youtube", "quic", "tls"},
			For:  []string{"youtube"},
		},
	}
}

// Filter returns strategies that apply to the given service ID.
func Filter(catalog []Strategy, targetID string) []Strategy {
	out := make([]Strategy, 0, len(catalog))
	for _, s := range catalog {
		if appliesTo(s, targetID) {
			out = append(out, s)
		}
	}
	return out
}
