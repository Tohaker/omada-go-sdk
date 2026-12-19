# IspInfoV2VO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IspArr** | Pointer to [**[]IspV2VO**](IspV2VO.md) | Isp info detail. | [optional] 
**Type** | Pointer to **int32** | Isp type, should be a value as follows:0 : single ISP1 : multiple ISPs | [optional] 

## Methods

### NewIspInfoV2VO

`func NewIspInfoV2VO() *IspInfoV2VO`

NewIspInfoV2VO instantiates a new IspInfoV2VO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIspInfoV2VOWithDefaults

`func NewIspInfoV2VOWithDefaults() *IspInfoV2VO`

NewIspInfoV2VOWithDefaults instantiates a new IspInfoV2VO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIspArr

`func (o *IspInfoV2VO) GetIspArr() []IspV2VO`

GetIspArr returns the IspArr field if non-nil, zero value otherwise.

### GetIspArrOk

`func (o *IspInfoV2VO) GetIspArrOk() (*[]IspV2VO, bool)`

GetIspArrOk returns a tuple with the IspArr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIspArr

`func (o *IspInfoV2VO) SetIspArr(v []IspV2VO)`

SetIspArr sets IspArr field to given value.

### HasIspArr

`func (o *IspInfoV2VO) HasIspArr() bool`

HasIspArr returns a boolean if a field has been set.

### GetType

`func (o *IspInfoV2VO) GetType() int32`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IspInfoV2VO) GetTypeOk() (*int32, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IspInfoV2VO) SetType(v int32)`

SetType sets Type field to given value.

### HasType

`func (o *IspInfoV2VO) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


