+++
Area = "projects"
+++

# Contributing

My [repository server](http://git.foosoft.net/) does not permit user registrations. You will not be able to create
issues or open pull requests. Hosting user content of any kind introduces many liabilities which I am not interested in
taking on. This results in a workflow that's somewhat different from GitHub and other social coding sites. Follow the
steps below if you are interested in participating in development.

## Reporting Issues and Asking Questions

I don't like the established method of tracking issues by creating and resolving tickets. It feels too much like work,
and I don't like doing bug triage. Instead, hop onto [Discord](https://discord.gg/R7fVDrjsUZ) and ask there. Other users
may be able to quickly help, and this keeps the process light and informal.

## Submitting Code Changes

Instead of forking and submitting pull requests, just email me your patch set at
[contrib@foosoft.net](mailto:contrib@foosoft.net). Creating a patch set is easy:

1.  Clone the project you wish to update:
    ```bash
    git clone git.foosoft.net/alex/name_of_project.git
    ```
2.  Implement your feature or fix.
3.  Create a patch set against the `origin/master` branch:
    ```bash
    git format-patch origin/master
    ```
4.  Email me the resulting `*.patch` files.

Asking on [Discord](https://discord.gg/R7fVDrjsUZ) before making large changes to make sure that your work is consistent
with the goals and scope of the project.
