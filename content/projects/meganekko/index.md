+++
Area = "projects"
CrumbParent = "projects"
GitHub = "meganekko"
Layout = "page"
Tags = ["cpp", "japanese", "meganekko", "wxwidgets", "tinyxml", "gpl license"]
Title = "Meganekko"
Description = " flash card program I created and used prior to switching to Anki."
Collection = "ProjectsAbandoned"
+++

Meganekko was a flash card program that I developed to make it easier to remember Japanese vocabulary and Kanji. It was
based on the principles of the [Leitner system](http://en.wikipedia.org/wiki/Leitner_system) and took advantage of
wxWidgets to construct a cross-platform user interface. Meganekko was written in C++ using the Code::Blocks IDE (project
files for Visual Studio are also available). Flashcard data was serialized to XML via the TinyXML library.

Although Meganekko eventually matured to a usable state, I stopped development after I discovered Anki, a more mature
and feature-rich application.

## Screenshots ##

[![Main window](img/main-thumb.png)](img/main.png)
[![Card editor](img/editor-thumb.png)](img/editor.png)
[![Options dialog](img/options-thumb.png)](img/options.png)
[![Flash card question](img/review1-thumb.png)](img/review1.png)
[![Flash card answer](img/review2-thumb.png)](img/review2.png)

## License ##

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program.  If not, see <http://www.gnu.org/licenses/>.
