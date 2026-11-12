import able.prog.FieldValue;
public class ViewHostControl{
 static final class Switch implements FieldValue.ValueView{
  boolean active;int queries;
  public boolean observes(){queries++;return active;}
  public FieldValue observe(Object value){return scalar(7L);}
 }
 static FieldValue scalar(Object value){return new FieldValue(value,"test",2,false,true,null,null);}
 public static void main(String[]args){
  Switch view=new Switch();FieldValue value=scalar(3L).withValueView(view);
  if(value.valueView()!=value||view.queries!=1)throw new AssertionError("initial host view");
  view.active=true;
  if(!value.outcomeValue().value.equals(7L)||view.queries!=2)throw new AssertionError("updated host view");
  if(!value.observedLayer().value.equals(7L)||view.queries!=3)throw new AssertionError("host layer");
  FieldValue outcome=value.asOutcome().outcomeValue();
  if(!outcome.value.equals(3L)||view.queries!=3)throw new AssertionError("outcome layer");
  if(!outcome.valueView().value.equals(7L)||view.queries!=4)throw new AssertionError("copied host view");
  System.out.println("host view contract passed");
 }
}