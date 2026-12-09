# Offline drive-alert interpretation

TapePilot can interpret an operator-captured binary TapeAlert log page. The local command reads a bounded regular file and performs no discovery, device open or SCSI command. Live TapeAlert probing remains unimplemented pending an independently captured profile that matches the SG node to the leased non-rewinding drive and qualifies the device's log-page behavior.

The accepted layout is an SSC sequential-access device, page 2Eh/subpage zero, with the complete four-byte page header and one-byte flag parameters. The parser requires exact declared length, rejects duplicate codes and unsupported parameter formats, and bounds the capture to 4096 bytes and 256 parameters. It preserves unknown codes and values. Missing flags remain unavailable. The changer-device TapeAlert layout is different and is refused. [sg3_utils page decoder](https://github.com/hreinecke/sg3_utils/blob/master/src/sg_logs.c)

Known severity interpretations cover flags 1–6 and the two cleaning indicators. Flag 20 reports cleaning as required, while 21 reports a cleaning request. Other codes remain numeric with unknown severity. `NONE_REPORTED` describes only the flags in that capture. It does not establish drive health, remaining capacity, cartridge identity or archive integrity. An unknown active flag produces overall unknown severity while retaining the highest known severity. Diagnostics never authorize writes or change media eligibility. [HPE TapeAlert page documentation](https://support.hpe.com/hpesc/public/docDisplay?docId=sd00006909en_us&docLocale=en_US&page=GUID-D7147C7F-2016-0901-0922-0000000005A5.html)

## Interpret an existing capture

Use an ordinary binary file with the raw page header, not ASCII hex or a decoded report. Supply the independently recorded layout and peripheral device type. PDT 1 means a sequential-access tape device. The reference identifies the operator's captured profile/evidence record and is recorded in the JSON output.

```sh
bin/tapepilot tape-alerts captured-tapealert.bin \
  --layout ssc-tapealert-2e-sp0-v1 \
  --qualification-ref local-read-profile-and-capture-record \
  --pdt 1
```

The result includes capture SHA-256, reported flags, known/unknown severity and nullable cleaning indicators. An unavailable value is null. Empty, truncated, unsupported or unqualified captures cannot produce a healthy-drive result. Synthetic fixture acceptance establishes parser behavior only.

## Optional supervised capture procedure

No live capture command was executed during implementation. A hardware operator must separately authorize this workflow after matching the configured ST and SG nodes to the same stable identity and HCTL, recording drive/firmware/kernel/utility versions, confirming supported page semantics and physical write protection, and stopping all application and other tape jobs. Acquire the same host advisory lease used by the native/container service. Do not issue the command against an unconfirmed SG node or alongside a running tape operation.

Reading TapeAlert can clear pending flags for the querying initiator. Capture the first response and retain its evidence before any repeat query. Confirm this behavior in the exact device manual. The following command template uses only a fixed LOG SENSE page and read-only open, with inquiry suppressed after identity matching has already been completed. It must be reviewed for the installed sg3_utils version and qualified device. It does not establish permission to use LOG SELECT, reset, save, arbitrary pages or arbitrary SCSI commands. [TapeAlert clearing behavior](https://support.hpe.com/hpesc/public/docDisplay?docId=sd00006909en_us&docLocale=en_US&page=GUID-D7147C7F-2016-0901-0922-0000000005A5.html), [sg_logs options](https://manpages.debian.org/bookworm/sg3-utils/sg_logs.8.en.html)

```sh
umask 077
# CONFIRMED_SG must come from the separately reviewed identity/profile record.
sg_logs --readonly --no_inq --page=0x2e,0x0 --control=1 \
  --maxlen=4096 --raw "$CONFIRMED_SG" >captured-tapealert.bin
sha256sum captured-tapealert.bin
```

Retain the exact command, exit status, capture time, matched identity/profile reference and raw hash outside the application. A failed query or absent flag is unavailable information. TapePilot has no live capture mode, no automatic cleaning operation and no authority to change hardware settings based on these reports. HP Ultrium LTO-5 physical compatibility remains pending operator qualification.
