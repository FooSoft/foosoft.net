+++
Area = "projects"
CrumbParent = "projects"
Layout = "page"
Tags = ["japanese", "kanji", "perl", "remembering the kanji", "wikipedia", "mit license", "research"]
Title = "Kanji Frequency"
Description = "Frequency analysis of Kanji in the Japanese Wikipedia and various novels."
Collection = "ProjectsComplete"
+++

I love learning new Kanji, probably too much in fact. Once I finished [Remembering The
Kanji](http://en.wikipedia.org/wiki/Remembering_the_Kanji) Volume 1 & 3 I couldn't just quit! I had to find more
characters to study! After memorizing another meager 25 or so Kanji to catch up to the proposed revision of the 常用漢字
standard, I tried to find good frequency lists on the internet but none were very extensive and had relatively limited
sample sizes.

At some point, an idea came to me that the Japanese Wikipedia would be a really good source of data. It could be
downloaded for offline processing and obviously includes every possible topic. I whipped up a couple of Perl scripts to
process the 20 gigabytes or so of data. About six hours later (maybe I should have done this in C++?) I had a nice
sorted table of characters ready for processing. I wrote a couple more scripts to generate reports that applied the
frequency data to the RTK1, RTK3, 常用漢字 (old and new), and finally the 人名用漢字 (just for fun) character lists.

After I completed by analysis of Wikipedia, I ran a slightly modified version of my script on a several gigabytes of
assorted novels in raw text format. I'm also including this data as it is another great indicator of actual Japanese
language usage. Depending on what kind of text you are planning on reading, this report may even be more suitable than
the original Wikipedia analysis.

These reports span over 500 million characters, (over 20k of which are unique).  This is obviously a tremendous amount
of data. Let me know if you want to see something else included in the reports about this data that isn't yet!

## Frequency Reports ##

+ **Wikipedia**
    - Reports for characters appearing at least
      [1](dl/report1.tar.gz),
      [10](dl/report10.tar.gz),
      [100](dl/report100.tar.gz),
      [1000](dl/report1000.tar.gz), or
      [10000](dl/report10000.tar.gz) times.
    - All of the Wikipedia reports in [compressed format](dl/reports.tar.gz) (from the above links).
    - Generator [Perl scripts and raw data](dl/scripts.tar.gz) that were used to process this data.
* **Novels**
    - Alternate sample report on [text from hundreds of novels](dl/novel/report.tar.gz).

## License ##

Permission is hereby granted, free of charge, to any person obtaining a copy of
this software and associated documentation files (the "Software"), to deal in
the Software without restriction, including without limitation the rights to
use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of
the Software, and to permit persons to whom the Software is furnished to do so,
subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS
FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR
COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

