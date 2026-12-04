#despliegue manual sin docker
#acceso ssh al servidor
ssh -i ~/.ssh/ssh-key-2026-11-20.key ubuntu@82.70.76.125
ssh arm1

#necesario para permitir conexiones al puerto 80 del servidor
sudo iptables -I INPUT -p tcp --dport 80 -j ACCEPT 
#revertir la regla
sudo iptables -D INPUT -p tcp --dport 80 -j ACCEPT

#se ejecuta en local
GOOS=linux GOARCH=arm64 go build -o execution .
scp ./execution arm1:/home/ubuntu/servidor
#el servidor necesita los archivos para servirlos
scp -r ./static arm1:/home/ubuntu/servidor
#se necesita sudo porque el 80 es un puerto privilegiado
sudo ./execution

#encontrar proceso en puerto 80
sudo ss -ltnp 'sport = :80'

#matar proceso
sudo kill pid


#---------despliegue con docker ---------
docker --host ssh://arm1 compose up --build -d
docker --host ssh://arm1 compose up -d
docker --host ssh://arm1 container list

docker --host ssh://arm1 compose down

#para ver el docker de mi servidor
DOCKER_HOST=ssh://arm1 lazydocker
