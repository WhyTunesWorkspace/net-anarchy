package strategy

// DefaultCatalog is the built-in list of winws strategies that Net Anarchy can try.
//
// The args are intentionally portable templates. Any hostlist/ipset/fake-file
// arguments should be supplied through config.winws_extra_args so that the same
// catalog works with different zapret bundles and file layouts.
func DefaultCatalog() []Strategy {
	return []Strategy{
		{
			ID:          "multisplit_sni",
			Name:        "MultiSplit SNI",
			Description: "Split the TLS ClientHello at the SNI boundary into several segments.",
			Args: []string{
				"--wf-tcp=80,443",
				"--dpi-desync=multisplit",
				"--dpi-desync-split-seqovl=1",
				"--dpi-desync-split-pos=sni",
			},
			Tags: []string{"tls", "split"},
		},
		{
			ID:          "fake_disorder",
			Name:        "Fake + Disorder",
			Description: "Send a fake packet, then real packets out of order.",
			Args: []string{
				"--wf-tcp=80,443",
				"--dpi-desync=fake,disorder2",
				"--dpi-desync-fooling=md5sig",
				"--dpi-desync-ttl=1",
			},
			Tags: []string{"tls", "fake"},
		},
		{
			ID:          "fake_split2",
			Name:        "Fake + Split2",
			Description: "Fake packet combined with split2 desync.",
			Args: []string{
				"--wf-tcp=80,443",
				"--dpi-desync=fake,split2",
				"--dpi-desync-fooling=md5sig",
				"--dpi-desync-repeats=2",
			},
			Tags: []string{"tls", "fake", "split"},
		},
		{
			ID:          "hostfakesplit",
			Name:        "Host Fake Split",
			Description: "Host-based fake split for HTTP and HTTPS.",
			Args: []string{
				"--wf-tcp=80,443",
				"--dpi-desync=fake,hostfakesplit",
				"--dpi-desync-fooling=md5sig",
				"--dpi-desync-hostfakesplit-mod=host=www.google.com",
			},
			Tags: []string{"http", "tls"},
		},
		{
			ID:          "syndata_multisplit",
			Name:        "Syndata Multisplit",
			Description: "SYN data with multisplit desync.",
			Args: []string{
				"--wf-tcp=443",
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
				"--wf-tcp=80,443",
				"--dpi-desync=disorder2",
			},
			Tags: []string{"tls", "disorder"},
		},
		{
			ID:          "fake_split",
			Name:        "Fake + Split",
			Description: "Fake packet plus plain split.",
			Args: []string{
				"--wf-tcp=80,443",
				"--dpi-desync=fake,split",
				"--dpi-desync-fooling=md5sig",
			},
			Tags: []string{"tls", "fake", "split"},
		},
		{
			ID:          "quic_fake",
			Name:        "QUIC Fake",
			Description: "Fake QUIC packets for UDP/443 (requires a fake QUIC file in winws_extra_args).",
			Args: []string{
				"--wf-udp=443",
				"--dpi-desync=fake",
				"--dpi-desync-repeats=6",
			},
			Tags: []string{"quic", "udp"},
		},
	}
}
