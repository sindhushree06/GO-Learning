package dependencyinversion

//high level modules should not depend on low level modules, both should depend on abstractions
//there should be some abstraction like interface on which both high level and low level module should depend on
//let's say our code is written in mongodb.then i wanna change it to sql. entire thing should be changed.
//Instead let's define an interface which will call let's say getUsers and logic will be written either in mongodb repo or sql repo.
//
