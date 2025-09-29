# Digi-Key Part Info Tool

A Go binary that fetches part information from the **Digi‑Key API v4** and exports it to CSV.
> Tested with **Go 1.25.1**

## Features
- Input: part numbers from `part_list.txt`.
- Output: CSV with description, status, manufacturer, operating temperature, package/case, mounting type, RoHS.
- Timestamped CSV filename (e.g., `digikey_20250929_091904.csv`).

## Build

Windows (PowerShell):
```powershell
go mod tidy
go build -o dkdump.exe
```

## Usage

1. **Get Digi‑Key API keys**  
   Sign in at https://developer.digikey.com/ → create an app → copy `client_id` and `client_secret`.

2. **Prepare input files**

Create `settings.txt`:
```
client_id=YOUR_CLIENT_ID
client_secret=YOUR_CLIENT_SECRET
```

Create `part_list.txt`:
```
# Example part numbers
MT25QU01GBBB8ESF-0SIT
TPS3808G01DBVR
8P34S1102NLGI
```

3. **Run**

```powershell
.\dkdump.exe
```

Follow the prompt in the terminal. A CSV file will be saved automatically with a timestamped name.

## Notes
- Digi‑Key free API quota is around 1000 requests/day (subject to Digi‑Key policy).
- Always verify exported data against your internal inventory before ordering.
