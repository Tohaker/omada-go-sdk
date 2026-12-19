# OswPortLayoutVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**OswPortLayoutMap** | Pointer to [**map[string][][]OswPortLayoutCoordinateVO**]([]OswPortLayoutCoordinateVO.md) | Port layout of each switch model. The map key is the device model, and the map value is the list of port layout coordinates. | [optional] 

## Methods

### NewOswPortLayoutVO

`func NewOswPortLayoutVO() *OswPortLayoutVO`

NewOswPortLayoutVO instantiates a new OswPortLayoutVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswPortLayoutVOWithDefaults

`func NewOswPortLayoutVOWithDefaults() *OswPortLayoutVO`

NewOswPortLayoutVOWithDefaults instantiates a new OswPortLayoutVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOswPortLayoutMap

`func (o *OswPortLayoutVO) GetOswPortLayoutMap() map[string][][]OswPortLayoutCoordinateVO`

GetOswPortLayoutMap returns the OswPortLayoutMap field if non-nil, zero value otherwise.

### GetOswPortLayoutMapOk

`func (o *OswPortLayoutVO) GetOswPortLayoutMapOk() (*map[string][][]OswPortLayoutCoordinateVO, bool)`

GetOswPortLayoutMapOk returns a tuple with the OswPortLayoutMap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOswPortLayoutMap

`func (o *OswPortLayoutVO) SetOswPortLayoutMap(v map[string][][]OswPortLayoutCoordinateVO)`

SetOswPortLayoutMap sets OswPortLayoutMap field to given value.

### HasOswPortLayoutMap

`func (o *OswPortLayoutVO) HasOswPortLayoutMap() bool`

HasOswPortLayoutMap returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


