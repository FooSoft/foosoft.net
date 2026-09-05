+++
Date = 2018-04-28
Description = "Installing Diablo II with the GLIDE3-to-OpenGL-Wrapper and PlugY on Linux using the original disk ISOs."
Title = "Installing Diablo II on Linux"
+++

Originally released in 2000, Diablo II can be a hassle to get up and running on any modern operating system. The setup process is even more involved if you wish to make the game look its best via the [GLIDE3-to-OpenGL-Wrapper](http://www.svenswrapper.de/english/), while enabling online-only features with [PlugY](http://plugy.free.fr/en/index.html) in single-player mode... all on Linux, using images of the original disks!

## Install Base Game and Expansion

1.  Install Wine:
    ```bash
    sudo apt-get install wine # for Ubuntu
    ```
    ```bash
    sudo dnf install wine # for Fedora
    ```
2.  Make a virtual CD-ROM directory in your home directory:
    ```bash
    mkdir ~/cdrom
    ```
3.  Mount the Diablo II install disk image:
    ```bash
    sudo mount -o loop /path/to/install.iso ~/cdrom
    ```
4.  Run `install.exe` from the CD-ROM, and select "Full Install" when prompted. \
    ![Diablo II installation options](./img/d2-install.png)
5.  When prompted to do so, unmount the currently inserted disk:
    ```bash
    sudo umount -f ~/cdrom
    ```
6.  Proceed to mount and unmount disk images as needed until installation is complete.
7.  The installer will prompt you to run the video test; skip this step for now. \
    ![Diablo II video test prompt](./img/video-test.png)
8.  Mount the expansion disk image, and install Diablo II: Lord of Destruction: \
    ![Diablo II: Lord of Destruction installation options](./img/d2lod-install.png)
9.  Copy over `d2xvideo.mpq` and `d2xmusic.mpq` from the expansion CD-ROM to your game install directory.
10. Update to the latest version of the game (1.14d at the time of this writing).

## Install GLIDE3-to-OpenGL-Wrapper

1.  Download and install [GLIDE3-to-OpenGL-Wrapper](http://www.svenswrapper.de/english/).
2.  Extract the glide wrapper to your game install directory and run `glide-init.exe`.
3.  Change the language to English if necessary by clicking the second-to-last button on the left. \
    ![GLIDE3-to-OpenGL-Wrapper settings](./img/glide-wrapper.png)
4.  Under the "Extensions" section, make sure the "WGL\_ARB\_render\_texture" checkbox is ticked.
5.  Under the "Settings" section, tick the *desktopresolution* checkbox.
6.  Under the "Renderer" section, tick the "no gamma" and "supersampling" checkboxes.
7.  Run `D2VidTst.exe` from the game directory and select "3dfx Glide": \
    ![The 3dfx Glide option in the Diablo II video test](./img/video-test-glide.png)

## Install PlugY

1.  Download and install [PlugY](http://plugy.free.fr/en/index.html). \
    ![PlugY installation options](./img/plugy.png)
2.  Edit the `PlugY.ini` file in the `Mod PlugY` directory; in the `LAUNCHING` section, set `Param=--3dfx`.
3.  Run `PlugY.exe` from the `Mod PlugY` directory to start the game (don't use `Game.exe` directly).
4.  Don't forget to change the resolution from 640x480 to 800x600 in the settings menu! \
    ![Diablo II video-resolution settings](./img/d2-settings.png)
