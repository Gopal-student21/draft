package render

// threeJS is the exported runtime that boots a three.js scene on every
// [data-block] canvas. It uses a vendored three.min.js (see three.go).
const threeJS = `
(function(){
  var mounts = document.querySelectorAll('.draft-scene3d-canvas');
  if (!mounts.length || typeof THREE === 'undefined') return;
  function boot(mount){
    var model = mount.dataset.model || '';
    var light = mount.dataset.light || 'studio';
    var speed = parseFloat(mount.dataset.speed || 0.5) || 0.5;
    var auto = mount.dataset.rotate === 'true';
    var controlsEnabled = mount.dataset.controls === 'true';
    var W = mount.clientWidth, H = mount.clientHeight;
    if (!W || !H) return;

    var renderer = new THREE.WebGLRenderer({ antialias: true, alpha: true });
    renderer.setSize(W, H);
    renderer.outputColorSpace = THREE.SRGBColorSpace;
    renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
    mount.appendChild(renderer.domElement);

    var scene = new THREE.Scene();
    var camera = new THREE.PerspectiveCamera(45, W / H, 0.1, 100);
    camera.position.set(0, 1.2, 5);

    // Lighting presets
    if (light === 'neon') {
      scene.add(new THREE.AmbientLight(0x111122, 1.2));
      var nl = new THREE.PointLight(0x8b5cf6, 2.5, 20); nl.position.set(-3, 2, 3); scene.add(nl);
      var n2 = new THREE.PointLight(0x22d3ee, 2, 20); n2.position.set(3, -1, 2); scene.add(n2);
    } else if (light === 'soft') {
      scene.add(new THREE.AmbientLight(0xffffff, 1.1));
      var sl = new THREE.DirectionalLight(0xffffff, 0.9); sl.position.set(2, 4, 3); scene.add(sl);
    } else {
      scene.add(new THREE.AmbientLight(0xffffff, 0.65));
      var dl = new THREE.DirectionalLight(0xffffff, 1.4); dl.position.set(3, 5, 4); scene.add(dl);
      var rim = new THREE.PointLight(0x6366f1, 1.6, 20); rim.position.set(-3, 1, -2); scene.add(rim);
    }

    var controls = null;
    if (controlsEnabled && typeof THREE.OrbitControls !== 'undefined') {
      controls = new THREE.OrbitControls(camera, renderer.domElement);
      controls.enableDamping = true;
      controls.enablePan = false;
      controls.minDistance = 2.5;
      controls.maxDistance = 12;
    }

    var obj = null;
    function fit(o){
      var box = new THREE.Box3().setFromObject(o);
      var size = box.getSize(new THREE.Vector3());
      var max = Math.max(size.x, size.y, size.z) || 1;
      var s = 2.4 / max;
      o.scale.setScalar(s);
      o.position.y = (-box.min.y * s) - ((box.max.y - box.min.y) * s) / 2;
    }

    function setModel(src){
      var gltf = typeof THREE.GLTFLoader !== 'undefined';
      if (gltf) {
        var loader = new THREE.GLTFLoader();
        loader.load(src, function(g){ obj = g.scene; scene.add(obj); fit(obj); },
          undefined, function(){ fallback(); });
      } else { fallback(); }
    }
    function fallback(){
      var geo = new THREE.IcosahedronGeometry(1, 1);
      var mat = new THREE.MeshStandardMaterial({ color: 0x6366f1, metalness: 0.6, roughness: 0.25 });
      obj = new THREE.Mesh(geo, mat);
      scene.add(obj);
    }

    if (model) { setModel(model); } else { fallback(); }

    var hover = false;
    mount.addEventListener('mousemove', function(ev){
      if (!controlsEnabled) {
        var r = mount.getBoundingClientRect();
        hover = true;
        var px = ((ev.clientX - r.left) / r.width) * 2 - 1;
        var py = ((ev.clientY - r.top) / r.height) * 2 - 1;
        camera.position.x += (px * 1.6 - camera.position.x) * 0.06;
        camera.position.y += (-py * 1.2 + 1.2 - camera.position.y) * 0.06;
        camera.lookAt(0, 0, 0);
      }
    });
    mount.addEventListener('mouseleave', function(){ hover = false; });

    function render(t){
      requestAnimationFrame(render);
      if (controls) controls.update();
      if (auto && obj && !hover) {
        obj.rotation.y += 0.005 * speed;
      }
      renderer.render(scene, camera);
    }
    render();
  }
  mounts.forEach(boot);
  window.addEventListener('resize', function(){
    mounts.forEach(function(m){
      if (m.__rendered) { m.__rendered(); }
    });
  });
})();
`
