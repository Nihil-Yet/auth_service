Сборка проекта:

```Bash
# Удалить пути при сборке и положить исполняемый файл в bin/
go build -trimpath -o bin/
```

Сгенерировать ключи:

```Bash
ssh-keygen -t rsa -f key.pem -m pkcs8 -N ""
ssh-keygen -f key.pem -e -m pkcs8 > key.pem.pub
```
