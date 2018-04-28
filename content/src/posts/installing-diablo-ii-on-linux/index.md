+++
Area = "posts"
Title = "Installing Diablo II on Linux"
Layout = "page"
Collection = "Posts"
CrumbParent = "posts"
Tags = ["diablo", "games", "guide"]
+++

Originally released in 2000, Diablo II can be a hassle to get up and running on any modern operating system. The setup
process is even more involved if you wish to make the game look its best via the
[GLIDE3-to-OpenGL-Wrapper](http://www.svenswrapper.de/english/), while enabling online-only features with
[PlugY](http://plugy.free.fr/en/index.html) in single player... all on Linux, using images of the original disks!


## Install Base Game and Expansion ##

1.  Install Wine:
    *   Ubuntu: `sudo apt-get install wine`
    *   Fedora: `sudo dnf install wine`
2.  Make a virtual CD-ROM directory in your home directory: `mkdir ~/cdrom`
3.  Mount the Diablo II install disk image: `sudo mount -o loop /path/to/install.iso ~/cdrom`
4.  Run `install.exe` from the CD-ROM, and select *Full Install* when prompted. \
    ![](./img/d2-install.png)
5.  When prompted to do so, unmount the currently inserted disk: `sudo umount -f ~/cdrom`
6.  Proceed to mount and unmount disk images as needed until installation is complete.
7.  The installer will prompt you to run the video test; skip this step for now. \
    ![](./img/video-test.png)
8.  Mount the expansion disk image, and install Diablo II Lord of Destruction: \
    ![](./img/d2lod-install.png)
9.  Copy over `d2xvideo.mpq` and `d2xmusic.mpq` from the expansion CD-ROM to your game install directory.
10. Download and install the [1.13d patch](./dl/LODPatch_113d.exe) or the [latest
    patch](https://us.battle.net/support/en/article/7836) if you will not be using PlugY.

## Install GLIDE3-to-OpenGL-Wrapper ##

1.  Download and install the latest version of the wrapper from the [official
    homepage](http://www.svenswrapper.de/english/) or [my local mirror](./dl/gl32ogl14e.zip).
2.  Extract the glide wrapper to your game install directory and run `glide-init.exe`.
3.  Change the language to English if necessary by clicking the second to last button on the left. \
    ![](./img/glide-wrapper.png).
4.  Under the *renderer* section, tick the *no gamma* checkbox.
5.  Under *Extensions*, un-tick all checkboxes to avoid potential visual artifacts.
6.  Run `D2VidTst.exe` from the game directory and select *3dfx Glide*: \
    ![](./img/video-test-glide.png).

## Install PlugY ##

1.  Download and install the latest version of the mod from the [official homepage](http://plugy.free.fr/en/index.html)
    or [my local mirror](./dl/PlugY_The_Survival_Kit_v11.02.exe).
2.  Edit the `PlugY.ini` file in the `Mod PlugY` directory:
    *   In the **LAUNCHING** section:
        *       Set `Param=--3dfx`
    *   In the **WINDOWED** section:
        *   Set `ActiveWindowed=1`
        *   Set `Maximized=1`
        *   Set `LockMouseOnStartup=1`
3.  Run `PlugY.exe` from the `Mod PlugY` directory to start the game (don't use `Game.exe` directly).
4.  Use `/LockMouse` and `/UnlockMouse` to lock and unlock the mouse to the game window.
5.  Don't forget to change the resolution from 640x480 to 800x600 in the settings menu! \
    ![](./img/d2-settings.png)
