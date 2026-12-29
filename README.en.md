# Destrava

**Your PC may have more to give.** Destrava finds out which graphics card you have, NVIDIA or Radeon, shows what is badly configured and adjusts the driver and Windows in one click. It's free, and it undoes everything if you don't like the result.

[**⬇ Download Destrava.exe**](../../releases/latest/download/Destrava.exe) for Windows 10 and 11, 64-bit. No installation.

*Português do Brasil, the official language: [README.md](README.md)*

The program opens in Brazilian Portuguese. Pick English, Spanish, French, German or Italian at the top right.

![Destrava in six languages](docs/img/idiomas.png)

## What it does

- **Optimize:** fills in the NVIDIA or AMD panel for you in three modes (Competitive, Balanced, Quality). Shows the current and the new value before changing anything.
- **Windows:** finds fast monitors stuck at 60 Hz, and sets Game Mode, background recording and GPU scheduling.
- **PC X-ray:** spots cable, slot, BIOS, memory and drive problems that no setting can fix, and says how to fix them.
- **Power:** switches the Windows power plan, including the hidden maximum performance one.
- **What's slowing you down:** measures heavy programs and closes them.
- **Advanced:** turns off services, startup programs and background features. What you already did shows as checked.
- **Undo:** saves how everything was and restores one item or all.
- **Updates:** finds, checks and installs new versions by itself.

## If Windows warns you

The `.exe` has no digital signature yet, so SmartScreen may say it doesn't know the program. Click **More info**, then **Run anyway**. All the code is here, GitHub itself builds each `.exe`, and `SHA256.txt` lets you check your download.

## What it doesn't do

It doesn't overclock, replace your driver, change game files, or turn off Defender, the firewall or Windows Update. It doesn't promise an FPS number: the gain depends on what was wrong before.

Real hardware tests so far: GeForce RTX 4070 (V-Sync, frame limit and texture filtering). Radeon, power plans and the X-ray were only tested on simulated drivers. Please report your results in the [issues](../../issues).

MIT license. A [Nerd Raiz](https://nerdraiz.com.br) project. NVIDIA, GeForce, AMD and Radeon belong to their owners, who have no connection with this project.
