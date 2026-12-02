# FreeMAS

Free Messaging Application Server

An experimental repository for developing a programmable SMS message processing server.

The idea is a server whose behavior is defined by scripts. Modules (PostgreSQL, logging, SMPP, and others) expose their
APIs to a DSL, while JavaScript scenarios configure connections and describe message processing.

The project is in an active experimental stage. Module structure, the DSL, and public APIs may change without backward
compatibility.
