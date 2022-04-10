+++
Area = "posts"
Layout = "page"
Collection = "Posts"
Tags = ["twitter", "guide"]
Date = 2018-07-22
Summary = "Taking a look at a couple of uBlock rules to block Twitter's forced engagement mechanism."
FeedName = "posts"
+++

# Decrapifying the Twitter Timeline

If you have been using [Twitter](https://twitter.com) as of recently that other people's "likes" are now showing up in
your timeline. To make matters even worse, you will get notifications about these "likes" even for people who you have
retweets blocked for... Fortunately, you can stop this nonsense and revert the timeline to its old behavior if you use
the [uBlock Origin](https://chrome.google.com/webstore/detail/ublock-origin/cjpalhdlnbpafiamejdnhcphjbkeiagm) browser
extension.

1.  Open the uBlock settings page.
2.  Select the "My filters" tab.
3.  Add the following filters:
    ```
    twitter.com##.tweet[data-component-context="suggest_activity_tweet"]
    twitter.com##.tweet[data-component-context="suggest_recycled_tweet_inline"]
    twitter.com##.tweet[data-component-context="suggest_pyle_tweet"]
    ```
4.  Enjoy a timeline with less noise!
