# noPerfection showcase

Various examples, both full scoped apps, and modification, extension of various modules of noPerfection.

The [tutorial](./tutorial) has a series of tutorials to start creating a noPerfection apps.

## Tutorial content

 [tutorial](./tutorial/README.md) readme walks you through the core concepts of `noPerfection`.

- **0** [hello world](./tutorial/000-hello-world/) creates minimal service with the `hello` route. It greets the user.
- **1** [manager socket](./tutorial/001-manager-socket/) explains how to manage the service remotely. Specifically send a close signal.
- **2** [configuration](./tutorial/002-hardcoded-topology/) configuring the service parameters programmatically, by changing its socket parameters.
- **3** [first proxy service](./tutorial/003-default-name-proxy/) adds `default-name` for the `hello` route, to add default name if user didn't pass.
- **4** [multiple proxies](./tutorial/004-multiple-proxies/) adds another proxy on a `name` route that upper cases names. Shows the proxy service pipelines as application architecture.
- **5** [handler dependency](./tutorial/005-handler-deps/) adds a new proxy as entry point, so we can add as many proxy pipe lines and change the app without behind the entrypoint.
- **6** [autostart](./tutorial/006-autostart-deps/) changing the protocol from tcp to ipc. In ipc protocol, service manages itself and automatically starts the application.
- **7** [single process, multi-thread](./tutorial/007-single-process/) **AI extension to help rewriting service as a module**.
- **8** [efficient scalability](./tutorial/008-efficient-scalibility/) shows first seeds of the `noPerfection` that depending on the service protocol generates and removes the unused code.
- **9** [self optimizing code](./tutorial/009-self-optimizing/) shows how it generates and removes unused code for for scaling or downscaling.
- **10** [security](./tutorial/010-security/) shows how secure is the applications.

