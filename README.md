# PokeLobby

notas para que no se me olvide porque estoy medio wey y si pasa mucho tiempo que no le muevo se me olvida:
acuerdate que el html/template del go requiere de plantillas como lo dice, las cuales obviamente estan todas en la carpeta
de templates, una vez con la plantilla creada, se hace como un html normal con sus estilos (obviamente yo no hice nada del frontend)
y con el main.go las renderizas, siempre que creas una nueva plantilla, se tiene que crear solo si es requerido una estructura con los 
datos que vas a necesitar para dicha plantilla, por ejemplo, el PageData que tiene muchos campos que corresponden a informacion que se 
tiene que renderizar junto con el html para que carguen las cosas donde haya codigo de go en la plantilla. Como son varias plantillas 
las que se utilizan que requieren de un mismo layout es que esta la variable templates como un map. En el pagefiles van los nombres que 
luego se iran a renderizar y hasta ahorita todas las plantillas funcionan con la funcion init() unico para todas y con la funcion render()
como su nombre lo dice, se encarga de renderizar los layouts y se usa la variable del princpio y como devuelve dos resultados pues tiene 
asignados dos variables para ver si no da error. Ya las funciones que son independientes entre cada plantilla son las handler que en pocas
palabras se encargan de las peticiones del usuario y renderizar datos de la pagina. Ya en la funcion main del programa esta el mux que es 
como un router del servidor. De momento es todo gg