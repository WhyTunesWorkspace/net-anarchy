package strategy

// DefaultCatalog is the built-in list of winws strategies that Net Anarchy can try.
//
// {BIN} is expanded by the engine to the absolute path of the directory that
// contains winws.exe (and the fake TLS/QUIC files). The per-service hostlist is
// appended automatically as --hostlist=<generated file>.
func DefaultCatalog() []Strategy {
	return []Strategy{
		{
			ID:          "multisplit_sni",
			Name:        "MultiSplit SNI",
			Description: "Split the TLS ClientHello at the SNI boundary into several segments.",
			Args: []string{
				"--wf-tcp=80,443,2053,2083,2087,2096,8443",
				"--dpi-desync=multisplit",
				"--dpi-desync-split-seqovl=1",
				"--dpi-desync-split-pos=sni",
			},
			Tags: []string{"tls", "split"},
		},
		{
			ID:          "multisplit_pattern",
			Name:        "MultiSplit Pattern",
			Description: "MultiSplit with the 4pda TLS pattern used by the Flowseal bundle.",
			Args: []string{
				"--wf-tcp=80,443,2053,2083,2087,2096,8443",
				"--dpi-desync=multisplit",
				"--dpi-desync-split-seqovl=568",
				"--dpi-desync-split-pos=1",
				"--dpi-desync-split-seqovl-pattern={BIN}/tls_clienthello_4pda_to.bin",
			},
			Tags: []string{"tls", "split"},
		},
		{
			ID:          "fake_fakedsplit",
			Name:        "Fake + FakeDSplit",
			Description: "Fake TLS packet plus fake split with the Google/STUN patterns.",
			Args: []string{
				"--wf-tcp=80,443,2053,2083,2087,2096,8443",
				"--dpi-desync=fake,fakedsplit",
				"--dpi-desync-repeats=6",
				"--dpi-desync-fooling=ts",
				"--dpi-desync-fakedsplit-pattern=0x00",
				"--dpi-desync-fake-tls={BIN}/stun.bin",
				"--dpi-desync-fake-tls={BIN}/tls_clienthello_www_google_com.bin",
				"--dpi-desync-fake-http={BIN}/tls_clienthello_www_sferum_ru.bin",
			},
			Tags: []string{"tls", "fake", "split"},
		},
		{
			ID:          "fake_disorder",
			Name:        "Fake + Disorder",
			Description: "Fake TLS packet, then real packets out of order.",
			Args: []string{
				"--wf-tcp=80,443,2053,2083,2087,2096,8443",
				"--dpi-desync=fake,disorder2",
				"--dpi-desync-fooling=md5sig",
				"--dpi-desync-ttl=1",
				"--dpi-desync-fake-tls={BIN}/stun.bin",
			},
			Tags: []string{"tls", "fake"},
		},
		{
			ID:          "fake_split2",
			Name:        "Fake + Split2",
			Description: "Fake TLS packet combined with split2 desync.",
			Args: []string{
				"--wf-tcp=80,443,2053,2083,2087,2096,8443",
				"--dpi-desync=fake,split2",
				"--dpi-desync-fooling=md5sig",
				"--dpi-desync-repeats=2",
				"--dpi-desync-fake-tls={BIN}/stun.bin",
			},
			Tags: []string{"tls", "fake", "split"},
		},
		{
			ID:          "hostfakesplit",
			Name:        "Host Fake Split",
			Description: "Host-based fake split for HTTP and HTTPS.",
			Args: []string{
				"--wf-tcp=80,443,2053,2083,2087,2096,8443",
				"--dpi-desync=fake,hostfakesplit",
				"--dpi-desync-fooling=md5sig",
				"--dpi-desync-hostfakesplit-mod=host=www.google.com",
				"--dpi-desync-fake-tls={BIN}/stun.bin",
			},
			Tags: []string{"http", "tls"},
		},
		{
			ID:          "syndata_multisplit",
			Name:        "Syndata Multisplit",
			Description: "SYN data with multisplit desync.",
			Args: []string{
				"--wf-tcp=443,2053,2083,2087,2096,8443",
				"--dpi-desync=syndata,multisplit",
				"--dpi-desync-split-pos=1",
			},
			Tags: []string{"tls", "syn"},
		},
		{
			ID:          "disorder2",
			Name:        "Disorder2",
			Description: "Simple out-of-order packet delivery.",
			Args: []string{
				"--wf-tcp=80,443,2053,2083,2087,2096,8443",
				"--dpi-desync=disorder2",
			},
			Tags: []string{"tls", "disorder"},
		},
		{
			ID:          "fake_split",
			Name:        "Fake + Split",
			Description: "Fake TLS packet plus plain split.",
			Args: []string{
				"--wf-tcp=80,443,2053,2083,2087,2096,8443",
				"--dpi-desync=fake,split",
				"--dpi-desync-fooling=md5sig",
				"--dpi-desync-fake-tls={BIN}/stun.bin",
			},
			Tags: []string{"tls", "fake", "split"},
		},
		{
			ID:          "quic_fake",
			Name:        "QUIC Fake",
			Description: "Fake QUIC packets for UDP/443.",
			Args: []string{
				"--wf-udp=443",
				"--dpi-desync=fake",
				"--dpi-desync-repeats=6",
				"--dpi-desync-fake-quic={BIN}/quic_initial_www_google_com.bin",
			},
			Tags: []string{"quic", "udp"},
		},
	}
}
