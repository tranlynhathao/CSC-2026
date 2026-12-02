# CSC 2026 finals: category A, 16 October 2026

Team **HCMUS-ForFreeFood** was team02 and had six service hosts, `172.16.102.102`-`.111`. The day had two phases:

1. **Recovery.** Before the start, ransomware had encrypted 43 files across the six services: edge proxy (nginx), Gitea, CI runner, Jenkins, internal DNS (Unbound) and a payroll web app. A service scored only when its files were back byte for byte, it was running again, and the recovery flag was submitted. Rebooting, killing processes, deleting or running the sample, and decrypting a file in place were all forbidden.
2. **Attack-defence.** Every team's copy of every service was reachable from every other team. Flags planted inside a service were worth points to whoever pulled them out.

| Folder | Contents |
|---|---|
| [1-recovery-ransomware](1-recovery-ransomware/) | analysis of the unlocker `/opt/debug/gdb`, the decryptor rebuilt from it, the organisers' inventory, and the restore scripts and runbook used on the day |
| [2-attack-defense/payslip-portal](2-attack-defense/payslip-portal/) | the payroll service's source as handed out, and the exploit for its three-bug chain (padding oracle, template file write, yaegi code execution) |

The long-form write-up of both parts is on the blog: <https://tranlynhathao.github.io/blog/2026/csc-2026/>.

The team took the Category A consolation prize.
