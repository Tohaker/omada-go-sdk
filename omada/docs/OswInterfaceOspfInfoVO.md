# OswInterfaceOspfInfoVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AreaId** | Pointer to **string** | OSPF area ID that the interface belongs to. | [optional] 
**ProcessId** | Pointer to **int32** | OSPF process ID that the interface belongs to. | [optional] 

## Methods

### NewOswInterfaceOspfInfoVO

`func NewOswInterfaceOspfInfoVO() *OswInterfaceOspfInfoVO`

NewOswInterfaceOspfInfoVO instantiates a new OswInterfaceOspfInfoVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswInterfaceOspfInfoVOWithDefaults

`func NewOswInterfaceOspfInfoVOWithDefaults() *OswInterfaceOspfInfoVO`

NewOswInterfaceOspfInfoVOWithDefaults instantiates a new OswInterfaceOspfInfoVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAreaId

`func (o *OswInterfaceOspfInfoVO) GetAreaId() string`

GetAreaId returns the AreaId field if non-nil, zero value otherwise.

### GetAreaIdOk

`func (o *OswInterfaceOspfInfoVO) GetAreaIdOk() (*string, bool)`

GetAreaIdOk returns a tuple with the AreaId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAreaId

`func (o *OswInterfaceOspfInfoVO) SetAreaId(v string)`

SetAreaId sets AreaId field to given value.

### HasAreaId

`func (o *OswInterfaceOspfInfoVO) HasAreaId() bool`

HasAreaId returns a boolean if a field has been set.

### GetProcessId

`func (o *OswInterfaceOspfInfoVO) GetProcessId() int32`

GetProcessId returns the ProcessId field if non-nil, zero value otherwise.

### GetProcessIdOk

`func (o *OswInterfaceOspfInfoVO) GetProcessIdOk() (*int32, bool)`

GetProcessIdOk returns a tuple with the ProcessId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessId

`func (o *OswInterfaceOspfInfoVO) SetProcessId(v int32)`

SetProcessId sets ProcessId field to given value.

### HasProcessId

`func (o *OswInterfaceOspfInfoVO) HasProcessId() bool`

HasProcessId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


