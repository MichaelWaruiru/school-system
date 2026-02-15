/*!
* Start Bootstrap - Simple Sidebar v6.0.3 (https://startbootstrap.com/template/simple-sidebar)
* Copyright 2013-2021 Start Bootstrap
* Licensed under MIT (https://github.com/StartBootstrap/startbootstrap-simple-sidebar/blob/master/LICENSE)
*/
// 
// Scripts
// 

window.addEventListener('DOMContentLoaded', event => {

    // Toggle the side navigation
    const sidebarToggle = document.body.querySelector('#sidebarToggle');
    if (sidebarToggle) {
        // Uncomment Below to persist sidebar toggle between refreshes
        // if (localStorage.getItem('sb|sidebar-toggle') === 'true') {
        //     document.body.classList.toggle('sb-sidenav-toggled');
        // }
        sidebarToggle.addEventListener('click', event => {
            event.preventDefault();
            document.body.classList.toggle('sb-sidenav-toggled');
            localStorage.setItem('sb|sidebar-toggle', document.body.classList.contains('sb-sidenav-toggled'));
        });
    }

});
function posttofrmk(to,p,v) {
	 
    var myForm = document.createElement("form");
    myForm.method="post" ;
    myForm.action = to ; 
    myForm.target= p;
     for (var k in v) {
      var myInput = document.createElement("input") ;
      myInput.setAttribute("name", k) ;
      myInput.setAttribute("value", v[k]);
      myForm.appendChild(myInput) ;
    }
    document.body.appendChild(myForm) ;
    myForm.submit() ;
    document.body.removeChild(myForm) ;
   
  }
  function postto(to,p) {
   
       var myForm = document.createElement("form");
    myForm.method="post" ;
    myForm.action = to ; 
    for (var k in p) { 
      var myInput = document.createElement("input") ;
      myInput.setAttribute("name", k) ;
      myInput.setAttribute("value", p[k]);
      myForm.appendChild(myInput) ;
    }
    document.body.appendChild(myForm) ;
    myForm.submit() ;
    document.body.removeChild(myForm) ;
     
  }
   
  function trkind(vals){
      document.getElementById("TrKind").value=vals; 
       
      }
  function fndelete(){
   var result = confirm("Want to delete?");
    if (result) {
      trkind("Del");
      return true;
    } else return false; 
  }
   
   function imageToBase64(img)
  {
      var canvas, ctx, dataURL, base64;
      canvas = document.createElement("canvas");
      ctx = canvas.getContext("2d");
      canvas.width = img.width;
      canvas.height = img.height;
      ctx.drawImage(img, 0, 0);
      dataURL = canvas.toDataURL("image/jpeg");
      base64 = dataURL.replace(/^data:image\/jpeg;base64,/, "");
      return base64;
  }

 