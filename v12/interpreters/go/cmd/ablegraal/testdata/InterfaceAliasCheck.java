import able.prog.FieldValue;
import able.prog.NominalFields;
import able.prog.Outcome;
import java.lang.reflect.Method;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.zip.ZipFile;

public final class InterfaceAliasCheck {
    static long read(Object view) throws Exception {
        return (Long)view.getClass().getMethod("read").invoke(view);
    }
    public static void main(String[] args) throws Exception {
        Class<?> cellType=Class.forName("able.prog.S_Cell");
        Object cell=cellType.getConstructor().newInstance();
        Object other=cellType.getConstructor().newInstance();
        cellType.getField("value").setLong(cell,7);
        cellType.getField("value").setLong(other,13);
        Object view=Class.forName("able.prog.Program").getMethod("make",cellType).invoke(null,cell);
        Object missing=Class.forName("able.prog.S_Missing").getConstructor().newInstance();
        var methods=new ArrayList<Method>();
        try (var zip=new ZipFile(Path.of(args[0]).toFile())) {
            for (var entry:zip.stream().filter(e->e.getName().startsWith("able/prog/DynamicAdapter_")&&e.getName().endsWith(".class")).toList()) {
                Class<?> type=Class.forName(entry.getName().replace('/','.').replace(".class",""));
                for (Method method:type.getMethods()) if (method.getName().equals("adapt")&&method.getParameterCount()==1&&method.getParameterTypes()[0]==FieldValue.class) methods.add(method);
            }
        }
        if (methods.size()!=1) throw new AssertionError("adapter count "+methods.size());
        Method adapt=methods.getFirst();
        FieldValue repeated=new FieldValue(cell,"7:Lable/prog/S_Cell;",0,false,true,(NominalFields)cell,cell);
        long checksum=0;
        for (int index=0;index<20000;index++) {
            Outcome result=(Outcome)adapt.invoke(null,repeated);
            if (!result.ok) throw new AssertionError("warmup conformance");
            checksum+=read(result.value);
        }
        if (checksum!=140000) throw new AssertionError("warmup checksum "+checksum);
        Object[][] cases={{cell,cell},{view,view},{cell,view},{view,cell},{view,null},{view,other},{cell,null},{missing,cell},{null,null}};
        for (Object[] pair:cases) {
            FieldValue snapshot=new FieldValue(pair[0],"7:Lable/prog/S_Cell;",pair[0]==null?6:0,false,true,(NominalFields)cell,pair[1]);
            Outcome result=(Outcome)adapt.invoke(null,snapshot);
            System.out.println(result.ok?Long.toString(read(result.value)):"absent");
        }
        Outcome held=(Outcome)adapt.invoke(null,new FieldValue(cell,"7:Lable/prog/S_Cell;",0,false,true,(NominalFields)cell,cell));
        cellType.getField("value").setLong(cell,11);
        System.out.println(read(held.value));
    }
}
