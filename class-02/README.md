# Homework for class 02

Build a `class-02` commandline tool with [0g-storage-client](https://github.com/0gfoundation/0g-storage-client) Go SDK, which can 
- upload a file to the 0g storage network
- download a file from the 0g storage network

## Basic usage

Make sure you replace your `ADDRESSS` and `PRIVATE_KEY` in the [.env](./.env) file.

### Upload
An exmample to to upload a file to the 0g storage network as below.

```bash
class-02 upload --file ./test
```

The command will output the `ROOTS` string in the end, please update the `ROOTS` field with it in the [.env](./.env) file for future downloading. You can also improve the upload function by updating `ROOTS` automatically with `godotenv.Write()`, but it's out of scope for this class.

### Download
An example to download a file from the 0g storage network as below.

```bash
class-02 download --file ./test
```
