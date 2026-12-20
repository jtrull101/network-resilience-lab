# Running a replay

Run commands from the repository root. The replay boots two Linux guests and sends traffic only inside the lab.

## Prepare the host

Use Linux on x86-64 with Go 1.27.5, Make, QEMU, xorriso and read/write access to `/dev/kvm`. Each guest uses two vCPUs and 1,536 MiB of RAM. Enable nested KVM if the host is itself a VM.

The lab checks the Ubuntu image before every boot. On a new host, download the same image used by CI and verify it before installing it. These commands use fish.

```fish
set image (mktemp)
set digest 04e8f2461a16a44e78a370284471f29616cdd9baf1893df25807b71f985b6c94
curl -fL https://cloud-images.ubuntu.com/releases/noble/release-20261017/ubuntu-24.04-server-cloudimg-amd64.img -o $image
and printf '%s  %s\n' $digest $image | sha256sum -c -
and sudo install -D -m 0444 $image /var/lib/ci-vm/images/cloud-04e8f2461a16.img
```

## Compare two versions

Run `make replay` for the files in `networks/factory/`. The lab uses `baseline.json` for the original network, `topology.json` for the candidate and `scenario.json` for both. Both guests must deliver all 450 readings in order. The fixture must reproduce the original latency failure.

To compare committed changes to `topology.json`, supply both full commit IDs. For example, the following compares the original factory network with the commit that raised the backup rate.

```fish
env LAB_BASE=340b8bd5d54a9fe69bd47804ba5a6094e91c97e9 LAB_HEAD=240e234fb956c9f6b2b2bed772c8108ac68902ac make replay
```

Both commits must be available locally. The scenario must be identical. In this mode the baseline may already pass. CI compares the pull request base with the proposed merge revision.

## Interpret the result

The P95 column measures the time from generating a reading to receiving its acknowledgement. A passing P95 can still leave individual readings late. The late count always uses 100 ms, even if you change the P95 budget. A failed guest leaves the comparison incomplete.

The live model supports one controller and broker, up to 32 nodes and 64 bidirectional links. It chooses the shortest path by hop count, breaking ties in file order. The selected link must be on that path and a backup must exist. The guest installs the alternate route explicitly.

## Other runs

| Command | What it measures |
|---|---|
| `make benchmark` | Graph construction and link counts for up to one million synthetic devices |
| `make compare` | OSPF, eBGP and endpoint density across Linux, Mininet, CORE and Containerlab |
| `make profile` | Setup time, CPU time and peak VM memory over three boots per engine and size |
| `make telemetry` | Backlog and recovery during an overloaded OSPF failover |

The engine trials also use curl, tar, bsdtar and a C compiler. Their preparation targets download and verify the required packages. The graph benchmark alone says nothing about how many live devices fit on a worker.
